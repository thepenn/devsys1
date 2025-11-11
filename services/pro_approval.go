package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kuzane/devops/internal/queue"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
)

// ApprovalService 审批服务接口
type ApprovalService interface {
	// ApproveStep 同意审批步骤
	ApproveStep(ctx context.Context, buildID, stepID int64, userID int64, comment string) error

	// RejectStep 拒绝审批步骤
	RejectStep(ctx context.Context, buildID, stepID int64, userID int64, comment string) error
}

type ApprovalServiceImpl struct {
	db    *store.DB
	queue queue.Queue
}

func NewApprovalService(db *store.DB, queue queue.Queue) ApprovalService {
	return &ApprovalServiceImpl{
		db:    db,
		queue: queue,
	}
}

// ApproveStep 同意审批步骤
func (a *ApprovalServiceImpl) ApproveStep(ctx context.Context, buildID, stepID int64, userID int64, comment string) error {
	// 1. 查询步骤
	var step model.Step
	if err := a.db.GetDB().WithContext(ctx).First(&step, stepID).Error; err != nil {
		return fmt.Errorf("step not found: %w", err)
	}

	// 2. 验证步骤类型和状态
	if step.Type != model.StepTypeApproval {
		return fmt.Errorf("step is not an approval step")
	}

	if step.Status != model.StepStatusWaitingApproval {
		return fmt.Errorf("step is not waiting for approval, current status: %s", step.Status)
	}

	// 3. 查询用户信息（获取用户名）
	var user model.User
	userName := fmt.Sprintf("User-%d", userID) // 默认值
	if err := a.db.GetDB().WithContext(ctx).Select("nickname", "username").First(&user, userID).Error; err == nil {
		// 优先使用昵称，如果没有则使用用户名
		if user.Nickname != "" {
			userName = user.Nickname
		} else {
			userName = user.Username
		}
	}

	// 4. 更新步骤状态为成功
	now := time.Now().Unix()
	updates := map[string]interface{}{
		"status":      model.StepStatusSuccess,
		"finished":    now,
		"updated_at":  now,
		"approved_by": userName,
		"approved_at": now,
	}

	if comment != "" {
		updates["approval_comment"] = comment
	}

	if err := a.db.GetDB().WithContext(ctx).
		Model(&model.Step{}).
		Where("id = ?", stepID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update step status: %w", err)
	}

	log.Info().
		Int64("build_id", buildID).
		Int64("step_id", stepID).
		Int64("user_id", userID).
		Str("step_name", step.Name).
		Msg("Approval step approved")

	// 4. 更新 Workflow 和 Build 状态
	if err := a.updateWorkflowAndBuildStatus(ctx, step.WorkflowID, buildID); err != nil {
		log.Error().Err(err).Msg("Failed to update workflow and build status")
		// 不返回错误，因为审批已经成功
	}

	// 5. 触发依赖的 workflow 中的步骤
	if err := a.triggerDependentWorkflows(ctx, buildID, step.WorkflowID); err != nil {
		log.Error().Err(err).Msg("Failed to trigger dependent workflows")
		// 不返回错误，因为审批已经成功
	}

	return nil
}

// RejectStep 拒绝审批步骤
func (a *ApprovalServiceImpl) RejectStep(ctx context.Context, buildID, stepID int64, userID int64, comment string) error {
	// 1. 查询步骤
	var step model.Step
	if err := a.db.GetDB().WithContext(ctx).First(&step, stepID).Error; err != nil {
		return fmt.Errorf("step not found: %w", err)
	}

	// 2. 验证步骤类型和状态
	if step.Type != model.StepTypeApproval {
		return fmt.Errorf("step is not an approval step")
	}

	if step.Status != model.StepStatusWaitingApproval {
		return fmt.Errorf("step is not waiting for approval, current status: %s", step.Status)
	}

	// 3. 查询用户信息（获取用户名）
	var user model.User
	userName := fmt.Sprintf("User-%d", userID) // 默认值
	if err := a.db.GetDB().WithContext(ctx).Select("nickname", "username").First(&user, userID).Error; err == nil {
		// 优先使用昵称，如果没有则使用用户名
		if user.Nickname != "" {
			userName = user.Nickname
		} else {
			userName = user.Username
		}
	}

	// 4. 更新步骤状态为失败
	now := time.Now().Unix()
	updates := map[string]interface{}{
		"status":      model.StepStatusFailure,
		"finished":    now,
		"updated_at":  now,
		"approved_by": userName,
		"approved_at": now,
		"error":       "Approval rejected by user",
	}

	if comment != "" {
		updates["approval_comment"] = comment
	}

	if err := a.db.GetDB().WithContext(ctx).
		Model(&model.Step{}).
		Where("id = ?", stepID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update step status: %w", err)
	}

	log.Info().
		Int64("build_id", buildID).
		Int64("step_id", stepID).
		Int64("user_id", userID).
		Str("step_name", step.Name).
		Msg("Approval step rejected")

	// 4. 更新 Workflow 和 Build 状态
	if err := a.updateWorkflowAndBuildStatus(ctx, step.WorkflowID, buildID); err != nil {
		log.Error().Err(err).Msg("Failed to update workflow and build status")
		// 不返回错误，因为拒绝已经成功
	}

	return nil
}

// triggerDependentWorkflows 触发依赖当前 workflow 的其他 workflow
func (a *ApprovalServiceImpl) triggerDependentWorkflows(ctx context.Context, buildID, completedWorkflowID int64) error {
	// 1. 查询 build 信息
	var build model.PipelineBuild
	if err := a.db.GetDB().WithContext(ctx).First(&build, buildID).Error; err != nil {
		return err
	}

	// 2. 查询已完成的 workflow
	var completedWorkflow model.Workflow
	if err := a.db.GetDB().WithContext(ctx).First(&completedWorkflow, completedWorkflowID).Error; err != nil {
		return err
	}

	// 2. 查询该 build 下所有 pending 状态的 workflow
	var pendingWorkflows []model.Workflow
	if err := a.db.GetDB().WithContext(ctx).
		Where("pipeline_id = ? AND status = ?", buildID, model.WorkflowStatusPending).
		Find(&pendingWorkflows).Error; err != nil {
		return err
	}

	// 3. 查询所有已完成的 workflow（用于检查依赖）
	var allWorkflows []model.Workflow
	if err := a.db.GetDB().WithContext(ctx).
		Where("pipeline_id = ?", buildID).
		Find(&allWorkflows).Error; err != nil {
		return err
	}

	// 创建 workflow 名称到状态的映射
	workflowStatusMap := make(map[string]model.WorkflowStatus)
	for _, wf := range allWorkflows {
		workflowStatusMap[wf.Name] = wf.Status
	}

	// 4. 检查每个 pending workflow 的依赖是否都已完成
	for _, pendingWf := range pendingWorkflows {
		if len(pendingWf.DependsOn) == 0 {
			continue
		}

		allDepsComplete := true
		for _, depWfName := range pendingWf.DependsOn {
			depStatus, exists := workflowStatusMap[depWfName]
			if !exists || depStatus != model.WorkflowStatusSuccess {
				allDepsComplete = false
				break
			}
		}

		// 如果所有依赖都已完成，触发该 workflow 的所有步骤
		if allDepsComplete {
			// 查询该 workflow 下的所有 pending 步骤
			var steps []model.Step
			if err := a.db.GetDB().WithContext(ctx).
				Where("workflow_id = ? AND status = ?", pendingWf.ID, model.StepStatusPending).
				Find(&steps).Error; err != nil {
				log.Error().Err(err).Int64("workflow_id", pendingWf.ID).Msg("Failed to query steps")
				continue
			}

			// 将步骤推送到队列
			for _, step := range steps {
				// 跳过审批步骤（由 checkAndActivateApprovalSteps 处理）
				if step.Type == model.StepTypeApproval {
					continue
				}

				task := &model.Task{
					ID:              fmt.Sprintf("build-%d-step-%d", buildID, step.ID),
					PipelineID:      buildID,
					WorkflowID:      step.WorkflowID,
					StepID:          step.ID,
					LegacyProjectID: build.LegacyProjectID,
					Name:            step.Name,
					Status:          model.TaskStatusPending,
					Labels: map[string]string{
						"pipeline_id":   fmt.Sprintf("%d", build.PipelineID),
						"pipeline_name": build.PipelineName,
						"build_number":  fmt.Sprintf("%d", build.BuildNumber),
						"branch":        build.Branch,
						"triggered_by":  build.TriggerBy,
					},
				}

				// 序列化 Step 数据
				stepData, err := json.Marshal(&step)
				if err != nil {
					log.Error().Err(err).Int64("step_id", step.ID).Msg("Failed to marshal step")
					continue
				}
				task.Data = stepData

				// 推送到队列
				if err := a.queue.PushAtOnce(ctx, []*model.Task{task}); err != nil {
					log.Error().Err(err).Int64("step_id", step.ID).Msg("Failed to push task to queue")
				} else {
					log.Info().
						Int64("workflow_id", pendingWf.ID).
						Str("workflow_name", pendingWf.Name).
						Int64("step_id", step.ID).
						Str("step_name", step.Name).
						Msg("Triggered step in dependent workflow")
				}
			}

			// 更新 workflow 状态为 running
			a.db.GetDB().WithContext(ctx).
				Model(&model.Workflow{}).
				Where("id = ?", pendingWf.ID).
				Updates(map[string]interface{}{
					"status":     model.WorkflowStatusRunning,
					"started":    time.Now().Unix(),
					"updated_at": time.Now().Unix(),
				})
		}
	}

	return nil
}

// triggerDependentSteps 触发依赖此步骤的后续步骤（已废弃，使用 triggerDependentWorkflows）
func (a *ApprovalServiceImpl) triggerDependentSteps(ctx context.Context, buildID, stepID int64) error {
	// 查询该 build 下所有 pending 状态的步骤
	var pendingSteps []model.Step
	if err := a.db.GetDB().WithContext(ctx).
		Where("pipeline_id = ? AND status = ?", buildID, model.StepStatusPending).
		Find(&pendingSteps).Error; err != nil {
		return err
	}

	// 查询已完成的步骤（用于检查依赖）
	var completedSteps []model.Step
	if err := a.db.GetDB().WithContext(ctx).
		Where("pipeline_id = ? AND status IN ?", buildID, []string{
			string(model.StepStatusSuccess),
			string(model.StepStatusFailure),
		}).
		Find(&completedSteps).Error; err != nil {
		return err
	}

	// 创建步骤名称到步骤的映射
	stepMap := make(map[string]*model.Step)
	for i := range completedSteps {
		stepMap[completedSteps[i].Name] = &completedSteps[i]
	}

	// 检查每个 pending 步骤的依赖是否都已完成
	for _, pendingStep := range pendingSteps {
		if len(pendingStep.DependsOn) == 0 {
			continue
		}

		allDepsComplete := true
		for _, depStepName := range pendingStep.DependsOn {
			depStep, exists := stepMap[depStepName]
			if !exists || depStep.Status != model.StepStatusSuccess {
				allDepsComplete = false
				break
			}
		}

		// 如果所有依赖都已完成，将步骤推送到队列
		if allDepsComplete && pendingStep.Type != model.StepTypeApproval {
			// 构建 Task
			task := &model.Task{
				ID:     fmt.Sprintf("build-%d-step-%d", buildID, pendingStep.ID),
				Name:   pendingStep.Name,
				Status: model.TaskStatusPending,
			}

			// 序列化 Step 数据
			stepData, err := json.Marshal(&pendingStep)
			if err != nil {
				log.Error().Err(err).Int64("step_id", pendingStep.ID).Msg("Failed to marshal step")
				continue
			}
			task.Data = stepData

			// 推送到队列
			if err := a.queue.PushAtOnce(ctx, []*model.Task{task}); err != nil {
				log.Error().Err(err).Int64("step_id", pendingStep.ID).Msg("Failed to push task to queue")
			} else {
				log.Info().
					Int64("step_id", pendingStep.ID).
					Str("step_name", pendingStep.Name).
					Msg("Triggered dependent step after approval")
			}
		}
	}

	return nil
}

// updateWorkflowAndBuildStatus 更新 Workflow 和 Build 状态
func (a *ApprovalServiceImpl) updateWorkflowAndBuildStatus(ctx context.Context, workflowID, buildID int64) error {
	// 1. 查询该 workflow 下的所有步骤
	var steps []model.Step
	if err := a.db.GetDB().WithContext(ctx).
		Where("workflow_id = ?", workflowID).
		Find(&steps).Error; err != nil {
		return err
	}

	// 2. 计算 workflow 状态
	workflowStatus := a.calculateWorkflowStatus(steps)

	// 3. 更新 workflow 状态
	now := time.Now().Unix()
	workflowUpdates := map[string]interface{}{
		"status":     workflowStatus,
		"updated_at": now,
	}

	// 如果 workflow 完成，设置 finished 时间
	if workflowStatus != model.WorkflowStatusPending && workflowStatus != model.WorkflowStatusRunning {
		workflowUpdates["finished"] = now
	}

	if err := a.db.GetDB().WithContext(ctx).
		Model(&model.Workflow{}).
		Where("id = ?", workflowID).
		Updates(workflowUpdates).Error; err != nil {
		return err
	}

	// 4. 检查是否所有 workflow 都完成，更新 build 状态
	var workflows []model.Workflow
	if err := a.db.GetDB().WithContext(ctx).
		Where("pipeline_id = ?", buildID).
		Find(&workflows).Error; err != nil {
		return err
	}

	// 检查是否还有 running 的 workflow
	hasRunning := false
	for _, wf := range workflows {
		if wf.Status == model.WorkflowStatusRunning {
			hasRunning = true
			break
		}
	}

	if !hasRunning {
		// 所有 workflow 都完成了，计算 build 状态
		buildStatus := a.calculateBuildStatus(workflows)

		buildUpdates := map[string]interface{}{
			"status":      buildStatus,
			"finished_at": now,
			"updated_at":  now,
		}

		if err := a.db.GetDB().WithContext(ctx).
			Model(&model.PipelineBuild{}).
			Where("id = ?", buildID).
			Updates(buildUpdates).Error; err != nil {
			return err
		}

		log.Info().
			Int64("build_id", buildID).
			Str("status", string(buildStatus)).
			Msg("Build status updated after approval rejection")
	}

	return nil
}

// calculateWorkflowStatus 计算 workflow 状态
func (a *ApprovalServiceImpl) calculateWorkflowStatus(steps []model.Step) model.WorkflowStatus {
	if len(steps) == 0 {
		return model.WorkflowStatusPending
	}

	hasRunning := false
	hasPending := false
	hasFailed := false
	allSuccess := true

	for _, step := range steps {
		switch step.Status {
		case model.StepStatusRunning:
			hasRunning = true
			allSuccess = false
		case model.StepStatusPending, model.StepStatusWaitingApproval:
			hasPending = true
			allSuccess = false
		case model.StepStatusFailure, model.StepStatusError:
			hasFailed = true
			allSuccess = false
		case model.StepStatusSuccess:
			// 继续
		default:
			allSuccess = false
		}
	}

	if hasRunning {
		return model.WorkflowStatusRunning
	}
	if hasFailed {
		return model.WorkflowStatusFailure
	}
	if allSuccess {
		return model.WorkflowStatusSuccess
	}
	if hasPending {
		return model.WorkflowStatusPending
	}

	return model.WorkflowStatusPending
}

// calculateBuildStatus 计算 build 状态
// 参考 Woodpecker: 如果有任何 workflow 失败，整个 build 就是失败
func (a *ApprovalServiceImpl) calculateBuildStatus(workflows []model.Workflow) model.PipelineStatus {
	hasFailure := false
	allCompleted := true

	for _, wf := range workflows {
		// 检查是否有失败的 workflow
		if wf.Status == model.WorkflowStatusFailure ||
			wf.Status == model.WorkflowStatusKilled ||
			wf.Status == "error" {
			hasFailure = true
		}

		// 检查是否所有 workflow 都完成了
		if wf.Status == model.WorkflowStatusPending ||
			wf.Status == model.WorkflowStatusRunning {
			allCompleted = false
		}
	}

	// 如果有失败，立即返回失败状态（即使还有 pending 的 workflow）
	if hasFailure {
		return model.PipelineStatusFailed
	}

	// 如果所有都完成且没有失败，返回成功
	if allCompleted {
		return model.PipelineStatusSuccess
	}

	// 否则还在运行中
	return model.PipelineStatusRunning
}
