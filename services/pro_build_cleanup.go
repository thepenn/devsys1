package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// BuildCleanupService 管理构建历史清理
type BuildCleanupService struct {
	store     *store.DB
	queue     chan int64
	mu        sync.Mutex
	scheduled map[int64]struct{}
	once      sync.Once
}

// NewBuildCleanupService 创建构建清理服务
func NewBuildCleanupService(db *store.DB) *BuildCleanupService {
	return &BuildCleanupService{
		store:     db,
		queue:     make(chan int64, 256),
		scheduled: make(map[int64]struct{}),
	}
}

// StartCleanupScheduler 启动后台清理任务
func (s *BuildCleanupService) StartCleanupScheduler(ctx context.Context) {
	s.once.Do(func() {
		go s.runWorker(ctx)
		go s.runDailySweep(ctx)
		go s.CleanupExpiredBuilds(ctx)
	})
}

// CheckAndCleanupAfterBuild 在构建完成后触发清理
func (s *BuildCleanupService) CheckAndCleanupAfterBuild(pipelineID int64) {
	s.ScheduleCleanup(pipelineID)
}

// ScheduleCleanup 将指定流水线加入清理队列
func (s *BuildCleanupService) ScheduleCleanup(pipelineID int64) {
	if pipelineID <= 0 {
		return
	}

	s.mu.Lock()
	if _, exists := s.scheduled[pipelineID]; exists {
		s.mu.Unlock()
		return
	}
	s.scheduled[pipelineID] = struct{}{}
	s.mu.Unlock()

	select {
	case s.queue <- pipelineID:
	default:
		go func() {
			s.queue <- pipelineID
		}()
	}
}

// CleanupExpiredBuilds 对所有流水线执行一次清理
func (s *BuildCleanupService) CleanupExpiredBuilds(ctx context.Context) {
	pipelineIDs, err := s.listAllPipelineIDs(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list pipelines for cleanup")
		return
	}

	for _, pipelineID := range pipelineIDs {
		if _, err := s.cleanupPipelineBuilds(ctx, pipelineID); err != nil {
			log.Error().
				Err(err).
				Int64("pipeline_id", pipelineID).
				Msg("Failed to cleanup pipeline builds")
		}
	}
}

func (s *BuildCleanupService) runWorker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case pipelineID := <-s.queue:
			cleaned, err := s.cleanupPipelineBuilds(ctx, pipelineID)

			if err != nil {
				log.Error().
					Err(err).
					Int64("pipeline_id", pipelineID).
					Msg("Pipeline cleanup failed")
			} else if cleaned > 0 {
				log.Info().
					Int64("pipeline_id", pipelineID).
					Int("cleaned_count", cleaned).
					Msg("Pipeline builds cleaned")
			} else {
				log.Debug().
					Int64("pipeline_id", pipelineID).
					Msg("No builds cleaned")
			}

			s.mu.Lock()
			delete(s.scheduled, pipelineID)
			s.mu.Unlock()
		}
	}
}

func (s *BuildCleanupService) runDailySweep(ctx context.Context) {
	timer := s.nextSweepTimer()
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.enqueueAllPipelines(ctx)
			timer.Reset(24 * time.Hour)
		}
	}
}

func (s *BuildCleanupService) nextSweepTimer() *time.Timer {
	now := time.Now()
	next := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	wait := next.Sub(now)
	log.Info().
		Time("next_cleanup", next).
		Dur("wait_duration", wait).
		Msg("Scheduled next build cleanup sweep")
	return time.NewTimer(wait)
}

func (s *BuildCleanupService) enqueueAllPipelines(ctx context.Context) {
	ids, err := s.listAllPipelineIDs(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list pipelines for sweep")
		return
	}
	for _, id := range ids {
		s.ScheduleCleanup(id)
	}
}

func (s *BuildCleanupService) listAllPipelineIDs(ctx context.Context) ([]int64, error) {
	var ids []int64
	if err := s.store.GetDB().
		WithContext(ctx).
		Model(&model.Pipeline{}).
		Select("id").
		Find(&ids).Error; err != nil {
		return nil, fmt.Errorf("failed to list pipeline ids: %w", err)
	}
	return ids, nil
}

func (s *BuildCleanupService) cleanupPipelineBuilds(ctx context.Context, pipelineID int64) (int, error) {
	db := s.store.GetDB().WithContext(ctx)

	var pipeline model.Pipeline
	if err := db.First(&pipeline, pipelineID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, fmt.Errorf("load pipeline failed: %w", err)
	}

	retentionDays := s.getRetentionDays(&pipeline)
	retentionCount := s.getRetentionCount(&pipeline)

	toDelete := make(map[int64]struct{})

	if retentionDays > 0 {
		cutoff := time.Now().AddDate(0, 0, -retentionDays).Unix()
		query := db.Model(&model.PipelineBuild{}).
			Select("id").
			Where("pipeline_id = ? AND created_at < ?", pipelineID, cutoff).
			Order("created_at ASC")

		if retentionCount > 0 {
			keepIDs, err := s.fetchLatestBuildIDs(ctx, pipelineID, retentionCount)
			if err != nil {
				return 0, err
			}
			if len(keepIDs) > 0 {
				query = query.Where("id NOT IN ?", keepIDs)
			}
		}

		var aged []int64
		if err := query.Find(&aged).Error; err != nil {
			return 0, fmt.Errorf("select aged builds failed: %w", err)
		}
		for _, id := range aged {
			toDelete[id] = struct{}{}
		}
	}

	if retentionCount > 0 {
		var excess []int64
		if err := db.Model(&model.PipelineBuild{}).
			Select("id").
			Where("pipeline_id = ?", pipelineID).
			Order("created_at DESC").
			Offset(retentionCount).
			Limit(math.MaxInt32).
			Find(&excess).Error; err != nil {
			return 0, fmt.Errorf("select excess builds failed: %w", err)
		}
		for _, id := range excess {
			toDelete[id] = struct{}{}
		}
	}

	if len(toDelete) == 0 {
		return 0, nil
	}

	buildIDs := make([]int64, 0, len(toDelete))
	for id := range toDelete {
		buildIDs = append(buildIDs, id)
	}

	deleted, err := s.deleteBuilds(ctx, buildIDs)
	if err != nil {
		return 0, err
	}

	return deleted, nil
}

func (s *BuildCleanupService) fetchLatestBuildIDs(ctx context.Context, pipelineID int64, limit int) ([]int64, error) {
	if limit <= 0 {
		return nil, nil
	}

	var ids []int64
	if err := s.store.GetDB().
		WithContext(ctx).
		Model(&model.PipelineBuild{}).
		Select("id").
		Where("pipeline_id = ?", pipelineID).
		Order("created_at DESC").
		Limit(limit).
		Find(&ids).Error; err != nil {
		return nil, fmt.Errorf("fetch latest build ids failed: %w", err)
	}
	return ids, nil
}

func (s *BuildCleanupService) deleteBuilds(ctx context.Context, buildIDs []int64) (int, error) {
	if len(buildIDs) == 0 {
		return 0, nil
	}

	tx := s.store.GetDB().WithContext(ctx).Begin()
	if tx.Error != nil {
		return 0, tx.Error
	}

	stepSubQuery := tx.Model(&model.Step{}).
		Select("id").
		Where("pipeline_id IN ?", buildIDs)

	if err := tx.
		Where("step_id IN (?)", stepSubQuery).
		Delete(&model.LogEntry{}).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("delete log entries failed: %w", err)
	}

	if err := tx.
		Where("pipeline_id IN ?", buildIDs).
		Delete(&model.Step{}).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("delete steps failed: %w", err)
	}

	if err := tx.
		Where("pipeline_id IN ?", buildIDs).
		Delete(&model.Workflow{}).Error; err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("delete workflows failed: %w", err)
	}

	result := tx.
		Where("id IN ?", buildIDs).
		Delete(&model.PipelineBuild{})
	if result.Error != nil {
		tx.Rollback()
		return 0, fmt.Errorf("delete builds failed: %w", result.Error)
	}

	if err := tx.Commit().Error; err != nil {
		return 0, fmt.Errorf("commit build cleanup failed: %w", err)
	}

	return int(result.RowsAffected), nil
}

func (s *BuildCleanupService) getRetentionDays(pipeline *model.Pipeline) int {
	if pipeline.Variables == nil {
		return 30
	}

	if value, ok := pipeline.Variables["BUILD_RETENTION_DAYS"]; ok {
		if days, err := strconv.Atoi(value); err == nil && days >= 0 {
			return days
		}
	}
	return 30
}

func (s *BuildCleanupService) getRetentionCount(pipeline *model.Pipeline) int {
	if pipeline.Variables == nil {
		return 50
	}

	if value, ok := pipeline.Variables["BUILD_RETENTION_COUNT"]; ok {
		if count, err := strconv.Atoi(value); err == nil && count >= 0 {
			return count
		}
	}
	return 50
}
