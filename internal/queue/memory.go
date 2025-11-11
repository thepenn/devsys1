package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
)

// MemoryQueue 内存队列实现
type MemoryQueue struct {
	sync.Mutex

	ctx    context.Context
	cancel context.CancelFunc

	pending       map[string]*model.Task // 待执行任务
	waitingOnDeps map[string]*model.Task // 等待依赖的任务
	running       map[string]*model.Task // 正在执行的任务
	complete      map[string]*model.Task // 已完成的任务

	// 任务取消函数（用于取消正在执行的任务）
	taskCancels map[string]context.CancelFunc

	workerChannels map[int64]chan struct{} // Agent Worker 通道（用于 kick）

	paused bool
}

// NewMemoryQueue 创建内存队列
func NewMemoryQueue(ctx context.Context) Queue {
	mq := &MemoryQueue{
		pending:        make(map[string]*model.Task),
		waitingOnDeps:  make(map[string]*model.Task),
		running:        make(map[string]*model.Task),
		complete:       make(map[string]*model.Task),
		taskCancels:    make(map[string]context.CancelFunc),
		workerChannels: make(map[int64]chan struct{}),
		paused:         false,
	}

	mq.ctx, mq.cancel = context.WithCancel(ctx)

	// 启动后台任务：定期清理已完成的任务
	go mq.cleanupLoop()

	return mq
}

// PushAtOnce 批量推送任务
func (m *MemoryQueue) PushAtOnce(ctx context.Context, tasks []*model.Task) error {
	m.Lock()
	defer m.Unlock()

	for _, task := range tasks {
		// 检查依赖
		if len(task.Dependencies) > 0 {
			// 有依赖，放入 waitingOnDeps
			if task.DepStatus == nil {
				task.DepStatus = make(map[string]string)
			}
			m.waitingOnDeps[task.ID] = task
			log.Debug().
				Str("task_id", task.ID).
				Str("task_name", task.Name).
				Strs("dependencies", task.Dependencies).
				Msg("Task added to waitingOnDeps")
		} else {
			// 无依赖，直接放入 pending
			m.pending[task.ID] = task
			log.Debug().
				Str("task_id", task.ID).
				Str("task_name", task.Name).
				Msg("Task added to pending")
		}
	}

	return nil
}

// Poll Agent 拉取任务
func (m *MemoryQueue) Poll(ctx context.Context, agentID int64, filter FilterFn) (*model.Task, error) {
	m.Lock()
	defer m.Unlock()

	if m.paused {
		return nil, fmt.Errorf("queue is paused")
	}

	// 查找最佳匹配的任务
	var bestTask *model.Task
	bestScore := -1

	for _, task := range m.pending {
		// 首先检查依赖是否已完成
		if !m.areDependenciesComplete(task) {
			log.Debug().
				Str("task_id", task.ID).
				Strs("dependencies", task.Dependencies).
				Msg("Task dependencies not yet complete, skipping")
			continue
		}

		match, score := filter(task)
		if match && score > bestScore {
			bestTask = task
			bestScore = score
		}
	}

	if bestTask == nil {
		return nil, ErrNotFound
	}

	// 从 pending 移到 running
	delete(m.pending, bestTask.ID)
	bestTask.Status = model.TaskStatusRunning
	bestTask.AgentID = agentID
	bestTask.StartedAt = time.Now().Unix()
	m.running[bestTask.ID] = bestTask

	log.Info().
		Str("task_id", bestTask.ID).
		Int64("agent_id", agentID).
		Msg("Task assigned to agent")

	return bestTask, nil
}

// areDependenciesComplete 检查任务的所有依赖是否已完成
// 注意：调用此方法前必须已经持有锁
func (m *MemoryQueue) areDependenciesComplete(task *model.Task) bool {
	if len(task.Dependencies) == 0 {
		return true // 无依赖，直接可执行
	}

	for _, depTaskID := range task.Dependencies {
		// 检查依赖任务是否在 complete 队列中
		depTask, exists := m.complete[depTaskID]
		if !exists {
			// 依赖任务不在 complete 队列，可能还在 pending 或 running
			return false
		}

		// 检查依赖任务是否成功完成
		if depTask.Status != model.TaskStatusSuccess {
			// 依赖任务失败，当前任务也不应执行
			log.Warn().
				Str("task_id", task.ID).
				Str("dep_task_id", depTaskID).
				Str("dep_status", string(depTask.Status)).
				Msg("Dependency task failed, current task cannot proceed")
			return false
		}
	}

	return true // 所有依赖都已成功完成
}

// Extend 延长任务执行时间（心跳）
func (m *MemoryQueue) Extend(ctx context.Context, agentID int64, taskID string) error {
	m.Lock()
	defer m.Unlock()

	task, exists := m.running[taskID]
	if !exists {
		return ErrNotFound
	}

	if task.AgentID != agentID {
		return ErrAgentMismatch
	}

	// 更新心跳时间（实际实现可以记录最后心跳时间）
	log.Debug().Str("task_id", taskID).Int64("agent_id", agentID).Msg("Task heartbeat")

	return nil
}

// Done 标记任务完成
func (m *MemoryQueue) Done(ctx context.Context, taskID string, exitStatus model.TaskStatus) error {
	m.Lock()
	defer m.Unlock()

	task, exists := m.running[taskID]
	if !exists {
		return ErrNotFound
	}

	// 从 running 移到 complete
	delete(m.running, taskID)
	task.Status = exitStatus
	task.FinishedAt = time.Now().Unix()
	m.complete[taskID] = task

	log.Info().
		Str("task_id", taskID).
		Str("status", string(exitStatus)).
		Msg("Task completed")

	// 更新依赖此任务的其他任务
	m.updateDependentTasks(taskID, exitStatus)

	return nil
}

// Error 标记任务失败
func (m *MemoryQueue) Error(ctx context.Context, taskID string, err error) error {
	m.Lock()
	defer m.Unlock()

	task, exists := m.running[taskID]
	if !exists {
		return ErrNotFound
	}

	// 从 running 移到 complete
	delete(m.running, taskID)
	task.Status = model.TaskStatusError
	task.Error = err.Error()
	task.FinishedAt = time.Now().Unix()
	m.complete[taskID] = task

	log.Error().
		Str("task_id", taskID).
		Err(err).
		Msg("Task failed")

	// 更新依赖此任务的其他任务
	m.updateDependentTasks(taskID, model.TaskStatusError)

	return nil
}

// ErrorAtOnce 批量标记任务失败
func (m *MemoryQueue) ErrorAtOnce(ctx context.Context, taskIDs []string, err error) error {
	for _, taskID := range taskIDs {
		m.Error(ctx, taskID, err)
	}
	return nil
}

// EvictAtOnce 批量从队列中移除任务
func (m *MemoryQueue) EvictAtOnce(ctx context.Context, taskIDs []string) error {
	m.Lock()
	defer m.Unlock()

	for _, taskID := range taskIDs {
		delete(m.pending, taskID)
		delete(m.waitingOnDeps, taskID)
		delete(m.running, taskID)
		log.Debug().Str("task_id", taskID).Msg("Task evicted")
	}

	return nil
}

// Wait 等待任务完成
func (m *MemoryQueue) Wait(ctx context.Context, taskID string) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			m.Lock()
			_, exists := m.complete[taskID]
			m.Unlock()

			if exists {
				return nil
			}
		}
	}
}

// Info 获取队列信息
func (m *MemoryQueue) Info(ctx context.Context) *model.QueueInfo {
	m.Lock()
	defer m.Unlock()

	info := &model.QueueInfo{
		Pending:       make([]*model.Task, 0, len(m.pending)),
		WaitingOnDeps: make([]*model.Task, 0, len(m.waitingOnDeps)),
		Running:       make([]*model.Task, 0, len(m.running)),
		Paused:        m.paused,
	}

	for _, task := range m.pending {
		info.Pending = append(info.Pending, task)
	}

	for _, task := range m.waitingOnDeps {
		info.WaitingOnDeps = append(info.WaitingOnDeps, task)
	}

	for _, task := range m.running {
		info.Running = append(info.Running, task)
	}

	info.Stats.Workers = len(m.workerChannels)
	info.Stats.Pending = len(m.pending)
	info.Stats.WaitingOnDeps = len(m.waitingOnDeps)
	info.Stats.Running = len(m.running)

	return info
}

// Pause 暂停队列
func (m *MemoryQueue) Pause() {
	m.Lock()
	defer m.Unlock()
	m.paused = true
	log.Info().Msg("Queue paused")
}

// Resume 恢复队列
func (m *MemoryQueue) Resume() {
	m.Lock()
	defer m.Unlock()
	m.paused = false
	log.Info().Msg("Queue resumed")
}

// KickAgentWorkers 踢掉指定 Agent 的所有 Worker
func (m *MemoryQueue) KickAgentWorkers(agentID int64) {
	m.Lock()
	ch, exists := m.workerChannels[agentID]
	m.Unlock()

	if exists {
		close(ch)
		m.Lock()
		delete(m.workerChannels, agentID)
		m.Unlock()
		log.Info().Int64("agent_id", agentID).Msg("Agent workers kicked")
	}
}

// updateDependentTasks 更新依赖已完成任务的其他任务
func (m *MemoryQueue) updateDependentTasks(completedTaskID string, status model.TaskStatus) {
	hasNewPendingTasks := false

	// 遍历 waitingOnDeps 中的任务
	for taskID, task := range m.waitingOnDeps {
		// 检查是否依赖已完成的任务
		for _, depID := range task.Dependencies {
			if depID == completedTaskID {
				// 更新依赖状态
				if task.DepStatus == nil {
					task.DepStatus = make(map[string]string)
				}
				task.DepStatus[depID] = string(status)

				// 检查是否所有依赖都已满足
				allDepsSatisfied := true
				for _, dep := range task.Dependencies {
					if depStatus, ok := task.DepStatus[dep]; !ok || depStatus == "" {
						allDepsSatisfied = false
						break
					}
				}

				// 如果所有依赖都已满足，检查是否应该运行
				if allDepsSatisfied && task.ShouldRun() {
					// 从 waitingOnDeps 移到 pending
					delete(m.waitingOnDeps, taskID)
					task.Status = model.TaskStatusPending
					m.pending[taskID] = task
					hasNewPendingTasks = true

					log.Info().
						Str("task_id", taskID).
						Strs("dependencies", task.Dependencies).
						Msg("Task dependencies satisfied, moved to pending")
				} else if allDepsSatisfied && !task.ShouldRun() {
					// 依赖都满足但条件不满足（例如 runs_on: failure 但依赖都成功了）
					delete(m.waitingOnDeps, taskID)
					task.Status = model.TaskStatusSkipped
					m.complete[taskID] = task

					log.Info().
						Str("task_id", taskID).
						Msg("Task dependencies satisfied but conditions not met, skipped")
				}
			}
		}
	}

	// 如果有新的待执行任务，通知所有 Agent
	if hasNewPendingTasks {
		log.Info().
			Str("completed_task", completedTaskID).
			Int("pending_count", len(m.pending)).
			Msg("New tasks available, notifying agents")
	}
}

// WithCancel 保存任务的取消函数（由 Server 在任务分配给 Agent 时调用）
func (m *MemoryQueue) WithCancel(taskID string, cancel context.CancelFunc) {
	m.Lock()
	defer m.Unlock()
	m.taskCancels[taskID] = cancel
}

// CancelTask 取消正在运行的任务
func (m *MemoryQueue) CancelTask(ctx context.Context, taskID string) error {
	m.Lock()
	defer m.Unlock()

	// 查找任务
	task, existsInRunning := m.running[taskID]
	if !existsInRunning {
		// 如果任务在 pending 中，直接移除
		if pendingTask, existsInPending := m.pending[taskID]; existsInPending {
			delete(m.pending, taskID)
			pendingTask.Status = model.TaskStatusFailure
			pendingTask.FinishedAt = time.Now().Unix()
			m.complete[taskID] = pendingTask
			log.Info().Str("task_id", taskID).Msg("Task cancelled from pending queue")
			return nil
		}
		return fmt.Errorf("task %s not found in running or pending queue", taskID)
	}

	// 调用 context cancel 函数，终止 Agent 的执行
	if cancelFunc, exists := m.taskCancels[taskID]; exists {
		log.Info().Str("task_id", taskID).Msg("Cancelling task by calling context cancel")
		cancelFunc() // 这会触发 Agent 的 context.Done()
		delete(m.taskCancels, taskID)
	}

	// 更新任务状态
	task.Status = model.TaskStatusFailure
	task.FinishedAt = time.Now().Unix()
	delete(m.running, taskID)
	m.complete[taskID] = task

	log.Info().Str("task_id", taskID).Msg("Task marked as cancelled")
	return nil
}

// cleanupLoop 定期清理已完成的任务
func (m *MemoryQueue) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.Lock()
			// 清理 1 小时前完成的任务
			cutoff := time.Now().Add(-1 * time.Hour).Unix()
			for taskID, task := range m.complete {
				if task.FinishedAt < cutoff {
					delete(m.complete, taskID)
					// 同时清理取消函数
					delete(m.taskCancels, taskID)
				}
			}
			count := len(m.complete)
			m.Unlock()

			log.Debug().Int("complete_tasks", count).Msg("Cleaned up old tasks")
		}
	}
}
