package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"gorm.io/gorm"
)

// Steps 步骤服务接口
type Steps interface {
	Create(context.Context, *model.Step) error
	Delete(context.Context, *model.Step) error
	Update(context.Context, *model.Step, ...string) error
	List(context.Context, *model.ListOptions) (*model.StepSet, error)
	Find(context.Context, *model.StepFindOptions) (*model.Step, error)

	// 执行相关
	Execute(ctx context.Context, step *model.Step) error
	ExecuteApprovalStep(ctx context.Context, step *model.Step) error
	ExecuteCommandStep(ctx context.Context, step *model.Step) error
}

// StepsImpl 步骤服务实现
type StepsImpl struct {
	db *store.DB
}

// NewSteps 创建步骤服务
func NewSteps(db *store.DB) Steps {
	return &StepsImpl{
		db: db,
	}
}

// Create 创建步骤
func (s *StepsImpl) Create(ctx context.Context, step *model.Step) error {
	return s.db.WithContext(ctx).Create(&step).Error
}

// Update 更新步骤
func (s *StepsImpl) Update(ctx context.Context, step *model.Step, fields ...string) error {
	updateFields := s.db.WithContext(ctx).Model(step)
	if len(fields) > 0 {
		updateFields = updateFields.Select(fields)
	}
	return updateFields.Updates(step).Error
}

// Delete 删除步骤
func (s *StepsImpl) Delete(ctx context.Context, step *model.Step) error {
	return s.db.GetDB().Delete(&step).Error
}

// List 查询步骤列表
func (s *StepsImpl) List(ctx context.Context, options *model.ListOptions) (*model.StepSet, error) {
	var (
		steps []*model.Step
		total int64
		tx    = s.db.GetDB().WithContext(ctx).Model(&model.Step{})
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
		Preload("Workflow").
		Find(&steps).Error

	return &model.StepSet{Total: total, Items: steps}, err
}

// Find 查找步骤（带关联查询）
func (s *StepsImpl) Find(ctx context.Context, options *model.StepFindOptions) (*model.Step, error) {
	out := &model.Step{}
	tx := s.db.WithContext(ctx).
		Preload("Workflow")

	if options.ID != "" {
		if err := tx.Where("id=?", options.ID).First(&out).Error; err != nil {
			return nil, err
		}
		return out, nil
	}

	if options.UUID != "" {
		if err := tx.Where("uuid=?", options.UUID).First(&out).Error; err != nil {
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

	return nil, gorm.ErrRecordNotFound
}

// Execute 执行步骤（根据类型分发）
func (s *StepsImpl) Execute(ctx context.Context, step *model.Step) error {
	// 1. 更新步骤状态为 running
	step.Status = model.StepStatusRunning
	step.Started = time.Now().Unix()
	if err := s.Update(ctx, step, "Status", "Started"); err != nil {
		return err
	}

	var err error

	// 2. 根据步骤类型执行不同的逻辑
	switch step.Type {
	case model.StepTypeApproval:
		err = s.ExecuteApprovalStep(ctx, step)
	case model.StepTypeCommands:
		err = s.ExecuteCommandStep(ctx, step)
	case model.StepTypePlugin:
		err = s.ExecutePluginStep(ctx, step)
	case model.StepTypeClone:
		err = s.ExecuteCloneStep(ctx, step)
	default:
		err = fmt.Errorf("unsupported step type: %s", step.Type)
	}

	// 3. 处理执行结果
	if err != nil {
		step.Status = model.StepStatusFailure
		step.Error = err.Error()
		step.ExitCode = 1
		step.Finished = time.Now().Unix()
		step.Duration = step.Finished - step.Started
		s.Update(ctx, step, "Status", "Error", "ExitCode", "Finished", "Duration")
		return err
	}

	// 审批步骤不在这里设置 success，而是在审批通过后设置
	if step.Type != model.StepTypeApproval {
		step.Status = model.StepStatusSuccess
		step.ExitCode = 0
		step.Finished = time.Now().Unix()
		step.Duration = step.Finished - step.Started
		if err := s.Update(ctx, step, "Status", "ExitCode", "Finished", "Duration"); err != nil {
			return err
		}
	}

	return nil
}

// ExecuteApprovalStep 执行审批步骤
func (s *StepsImpl) ExecuteApprovalStep(ctx context.Context, step *model.Step) error {
	if !step.NeedsApproval() {
		return errors.New("step is not an approval step")
	}

	// 注意：审批步骤现在由 gRPC 层的 checkAndActivateApprovalSteps 自动激活
	// 不再需要创建 PipelineApproval 记录，直接更新步骤状态即可

	// 更新步骤状态为 waiting_approval
	step.Status = model.StepStatusWaitingApproval
	if err := s.Update(ctx, step, "Status"); err != nil {
		return err
	}

	// 3. 发送通知（TODO: 集成 Slack/钉钉/企微）
	// sendApprovalNotification(approval)

	return nil
}

// ExecuteCommandStep 执行命令步骤（示例实现）
func (s *StepsImpl) ExecuteCommandStep(ctx context.Context, step *model.Step) error {
	// TODO: 这里应该调用容器执行引擎
	// 示例：在 Docker 容器中执行命令

	// 模拟执行
	time.Sleep(2 * time.Second)

	// 实际实现应该：
	// 1. 拉取镜像
	// 2. 创建容器
	// 3. 执行命令
	// 4. 收集日志
	// 5. 获取退出码

	fmt.Printf("Executing commands in step %s:\n", step.Name)
	for _, cmd := range step.Commands {
		fmt.Printf("  $ %s\n", cmd)
	}

	return nil
}

// ExecutePluginStep 执行插件步骤（示例实现）
func (s *StepsImpl) ExecutePluginStep(ctx context.Context, step *model.Step) error {
	// TODO: 插件执行逻辑
	// 例如：plugins/docker, plugins/slack, plugins/k8s

	fmt.Printf("Executing plugin step %s with image %s\n", step.Name, step.Image)
	time.Sleep(1 * time.Second)

	return nil
}

// ExecuteCloneStep 执行代码克隆步骤（示例实现）
func (s *StepsImpl) ExecuteCloneStep(ctx context.Context, step *model.Step) error {
	// TODO: Git clone 逻辑

	fmt.Printf("Cloning repository for step %s\n", step.Name)
	time.Sleep(1 * time.Second)

	return nil
}
