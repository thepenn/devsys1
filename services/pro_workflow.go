package services

import (
	"context"
	"errors"
	"time"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"gorm.io/gorm"
)

// Workflows 工作流服务接口
type Workflows interface {
	Create(context.Context, *model.Workflow) error
	Delete(context.Context, *model.Workflow) error
	Update(context.Context, *model.Workflow, ...string) error
	List(context.Context, *model.ListOptions) (*model.WorkflowSet, error)
	Find(context.Context, *model.WorkflowFindOptions) (*model.Workflow, error)

	// 执行相关
	Execute(ctx context.Context, workflow *model.Workflow) error
	Cancel(ctx context.Context, workflowID int64) error
}

// WorkflowsImpl 工作流服务实现
type WorkflowsImpl struct {
	db    *store.DB
	steps Steps
}

// NewWorkflows 创建工作流服务
func NewWorkflows(db *store.DB, steps Steps) Workflows {
	return &WorkflowsImpl{
		db:    db,
		steps: steps,
	}
}

// Create 创建工作流
func (w *WorkflowsImpl) Create(ctx context.Context, workflow *model.Workflow) error {
	return w.db.WithContext(ctx).Create(&workflow).Error
}

// Update 更新工作流
func (w *WorkflowsImpl) Update(ctx context.Context, workflow *model.Workflow, fields ...string) error {
	updateFields := w.db.WithContext(ctx).Model(workflow)
	if len(fields) > 0 {
		updateFields = updateFields.Select(fields)
	}
	return updateFields.Updates(workflow).Error
}

// Delete 删除工作流
func (w *WorkflowsImpl) Delete(ctx context.Context, workflow *model.Workflow) error {
	return w.db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 删除关联的步骤
		if err := tx.Where("workflow_id = ?", workflow.ID).Delete(&model.Step{}).Error; err != nil {
			return err
		}

		// 删除工作流本身
		if err := tx.Delete(&workflow).Error; err != nil {
			return err
		}

		return nil
	})
}

// List 查询工作流列表
func (w *WorkflowsImpl) List(ctx context.Context, options *model.ListOptions) (*model.WorkflowSet, error) {
	var (
		workflows []*model.Workflow
		total     int64
		tx        = w.db.GetDB().WithContext(ctx).Model(&model.Workflow{})
	)

	if options.Keyword != "" {
		tx = tx.Where("name LIKE ?", "%"+options.Keyword+"%")
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	if !options.All {
		offset := (options.Page - 1) * options.PerPage
		tx = tx.Offset(offset).Limit(options.PerPage)
	}

	err := tx.Order("created_at DESC").
		Preload("Pipeline").
		Preload("Steps").
		Find(&workflows).Error

	return &model.WorkflowSet{Total: total, Items: workflows}, err
}

// Find 查找工作流（带关联查询）
func (w *WorkflowsImpl) Find(ctx context.Context, options *model.WorkflowFindOptions) (*model.Workflow, error) {
	out := &model.Workflow{}
	tx := w.db.WithContext(ctx).
		Preload("Pipeline").
		Preload("Steps")

	if options.ID != "" {
		if err := tx.Where("id=?", options.ID).First(&out).Error; err != nil {
			return nil, err
		}
		return out, nil
	}

	if options.PipelineID != 0 && options.PID != 0 {
		if err := tx.Where("pipeline_id=? AND pid=?", options.PipelineID, options.PID).First(&out).Error; err != nil {
			return nil, err
		}
		return out, nil
	}

	if options.PipelineID != 0 && options.Name != "" {
		if err := tx.Where("pipeline_id=? AND name=?", options.PipelineID, options.Name).First(&out).Error; err != nil {
			return nil, err
		}
		return out, nil
	}

	return nil, gorm.ErrRecordNotFound
}

// Execute 执行工作流
func (w *WorkflowsImpl) Execute(ctx context.Context, workflow *model.Workflow) error {
	// 1. 更新工作流状态为 running
	workflow.Status = model.WorkflowStatusRunning
	workflow.Started = time.Now().Unix()
	if err := w.Update(ctx, workflow, "Status", "Started"); err != nil {
		return err
	}

	// 2. 查询该工作流的所有步骤
	var steps []*model.Step
	if err := w.db.GetDB().WithContext(ctx).
		Where("workflow_id = ?", workflow.ID).
		Order("pid ASC").
		Find(&steps).Error; err != nil {
		return err
	}

	if len(steps) == 0 {
		return errors.New("workflow has no steps")
	}

	// 3. 按顺序执行步骤
	for _, step := range steps {
		// 执行步骤
		if err := w.steps.Execute(ctx, step); err != nil {
			// 步骤失败
			workflow.Status = model.WorkflowStatusFailure
			workflow.Error = err.Error()
			workflow.Finished = time.Now().Unix()
			workflow.Duration = workflow.Finished - workflow.Started
			w.Update(ctx, workflow, "Status", "Error", "Finished", "Duration")
			return err
		}

		// 如果步骤是审批步骤且状态为 waiting_approval，暂停执行
		if step.Type == model.StepTypeApproval && step.Status == model.StepStatusWaitingApproval {
			// 工作流暂停，等待审批
			// 审批通过后会通过其他机制继续执行
			return nil
		}

		// 检查步骤是否被拒绝
		if step.Status == model.StepStatusRejected {
			workflow.Status = model.WorkflowStatusFailure
			workflow.Error = "step rejected: " + step.Name
			workflow.Finished = time.Now().Unix()
			workflow.Duration = workflow.Finished - workflow.Started
			w.Update(ctx, workflow, "Status", "Error", "Finished", "Duration")
			return errors.New("step rejected")
		}
	}

	// 4. 所有步骤执行成功
	workflow.Status = model.WorkflowStatusSuccess
	workflow.Finished = time.Now().Unix()
	workflow.Duration = workflow.Finished - workflow.Started
	if err := w.Update(ctx, workflow, "Status", "Finished", "Duration"); err != nil {
		return err
	}

	return nil
}

// Cancel 取消工作流
func (w *WorkflowsImpl) Cancel(ctx context.Context, workflowID int64) error {
	return w.db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 更新工作流状态
		if err := tx.Model(&model.Workflow{}).
			Where("id = ?", workflowID).
			Updates(map[string]interface{}{
				"status":   model.WorkflowStatusKilled,
				"finished": time.Now().Unix(),
			}).Error; err != nil {
			return err
		}

		// 取消所有 pending 和 running 的步骤
		if err := tx.Model(&model.Step{}).
			Where("workflow_id = ? AND status IN ?", workflowID, []model.StepStatus{
				model.StepStatusPending,
				model.StepStatusRunning,
				model.StepStatusWaitingApproval,
			}).
			Update("status", model.StepStatusKilled).Error; err != nil {
			return err
		}

		return nil
	})
}
