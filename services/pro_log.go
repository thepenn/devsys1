package services

import (
	"context"
	"fmt"
	"sync"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
)

// Logs 日志服务接口
type Logs interface {
	// Find 查询日志条目（按 step_id）
	Find(ctx context.Context, stepID int64) ([]*model.LogEntry, error)

	// Append 追加日志（批量）
	Append(ctx context.Context, entries []*model.LogEntry) error

	// Delete 删除日志（清理）
	Delete(ctx context.Context, stepID int64) error

	// Subscribe 订阅实时日志（SSE）
	Subscribe(ctx context.Context, stepID int64, logChan chan<- *model.LogEntry) error

	// Publish 发布日志到订阅者（实现 server.LogPublisher 接口）
	Publish(stepID int64, entry interface{})
}

// LogsImpl 日志服务实现
type LogsImpl struct {
	db          *store.DB
	subscribers map[int64][]chan<- *model.LogEntry
	mu          sync.RWMutex
}

// NewLogs 创建日志服务实例
func NewLogs(db *store.DB) Logs {
	return &LogsImpl{
		db:          db,
		subscribers: make(map[int64][]chan<- *model.LogEntry),
	}
}

// Find 查询日志条目（按 step_id，按行号排序）
func (l *LogsImpl) Find(ctx context.Context, stepID int64) ([]*model.LogEntry, error) {
	var logs []*model.LogEntry

	if err := l.db.GetDB().WithContext(ctx).
		Where("step_id = ?", stepID).
		Order("line ASC").
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to find logs: %w", err)
	}

	return logs, nil
}

// Append 追加日志（批量插入）
func (l *LogsImpl) Append(ctx context.Context, entries []*model.LogEntry) error {
	if len(entries) == 0 {
		return nil
	}

	if err := l.db.GetDB().WithContext(ctx).
		CreateInBatches(entries, 100).Error; err != nil {
		return fmt.Errorf("failed to append logs: %w", err)
	}

	return nil
}

// Delete 删除日志（清理，通常在删除 step 时调用）
func (l *LogsImpl) Delete(ctx context.Context, stepID int64) error {
	if err := l.db.GetDB().WithContext(ctx).
		Where("step_id = ?", stepID).
		Delete(&model.LogEntry{}).Error; err != nil {
		return fmt.Errorf("failed to delete logs: %w", err)
	}

	return nil
}

// Subscribe 订阅实时日志（参考 Woodpecker）
func (l *LogsImpl) Subscribe(ctx context.Context, stepID int64, logChan chan<- *model.LogEntry) error {
	// 1. 先发送历史日志
	historicalLogs, err := l.Find(ctx, stepID)
	if err != nil {
		return fmt.Errorf("failed to load historical logs: %w", err)
	}

	// 发送历史日志
	for _, entry := range historicalLogs {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case logChan <- entry:
		}
	}

	// 2. 注册订阅者以接收新日志
	l.mu.Lock()
	l.subscribers[stepID] = append(l.subscribers[stepID], logChan)
	subscriberCount := len(l.subscribers[stepID])
	l.mu.Unlock()

	log.Debug().
		Int64("step_id", stepID).
		Int("subscriber_count", subscriberCount).
		Msg("New log subscriber registered")

	// 3. 等待上下文取消
	<-ctx.Done()

	// 4. 取消订阅
	l.mu.Lock()
	defer l.mu.Unlock()

	subs := l.subscribers[stepID]
	for i, ch := range subs {
		if ch == logChan {
			// 从订阅列表中移除
			l.subscribers[stepID] = append(subs[:i], subs[i+1:]...)
			break
		}
	}

	// 如果没有订阅者了，删除 key
	if len(l.subscribers[stepID]) == 0 {
		delete(l.subscribers, stepID)
	}

	log.Debug().
		Int64("step_id", stepID).
		Msg("Log subscriber unregistered")

	return nil
}

// Publish 发布日志到所有订阅者（在 gRPC WriteLog 时调用）
// 实现 server.LogPublisher 接口
func (l *LogsImpl) Publish(stepID int64, entry interface{}) {
	// 类型断言
	logEntry, ok := entry.(*model.LogEntry)
	if !ok {
		log.Warn().
			Int64("step_id", stepID).
			Msg("Invalid log entry type")
		return
	}

	l.mu.RLock()
	defer l.mu.RUnlock()

	subscribers, exists := l.subscribers[stepID]
	if !exists || len(subscribers) == 0 {
		return
	}

	log.Debug().
		Int64("step_id", stepID).
		Int("subscriber_count", len(subscribers)).
		Msg("Publishing log to subscribers")

	// 向所有订阅者发送日志
	for _, ch := range subscribers {
		select {
		case ch <- logEntry:
		default:
			// 如果通道满了，跳过（避免阻塞）
			log.Warn().
				Int64("step_id", stepID).
				Msg("Log channel full, skipping")
		}
	}
}
