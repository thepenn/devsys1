package executor

import (
	"context"
	"errors"
	"time"

	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

func (e *Executor) updateWorkflowStatus(ctx context.Context, workflowID int64) {
	var steps []*model.Step
	if err := e.store.GetDB().WithContext(ctx).
		Where("workflow_id = ?", workflowID).
		Find(&steps).Error; err != nil {
		log.Error().Err(err).Int64("workflow_id", workflowID).Msg("Failed to load steps for workflow")
		return
	}

	if len(steps) == 0 {
		return
	}

	newStatus := calculateWorkflowStatus(steps)

	allStepsCompleted := true
	var latestFinished int64
	for _, step := range steps {
		if step.Status == model.StepStatusPending || step.Status == model.StepStatusRunning || step.Status == model.StepStatusWaitingApproval {
			allStepsCompleted = false
		}
		if step.Finished > latestFinished {
			latestFinished = step.Finished
		}
	}

	updates := map[string]interface{}{
		"status":     newStatus,
		"updated_at": time.Now().Unix(),
	}

	if allStepsCompleted {
		updates["finished"] = latestFinished
	}

	if err := e.store.GetDB().WithContext(ctx).
		Model(&model.Workflow{}).
		Where("id = ?", workflowID).
		Updates(updates).Error; err != nil {
		log.Error().Err(err).Int64("workflow_id", workflowID).Msg("Failed to update workflow status")
		return
	}

	log.Info().
		Int64("workflow_id", workflowID).
		Str("status", string(newStatus)).
		Msg("Workflow status updated")
}

func calculateWorkflowStatus(steps []*model.Step) model.WorkflowStatus {
	status := model.WorkflowStatusSuccess

	for _, step := range steps {
		switch step.Status {
		case model.StepStatusError, model.StepStatusFailure, model.StepStatusKilled:
			return model.WorkflowStatus(step.Status)
		case model.StepStatusRunning, model.StepStatusWaitingApproval:
			status = model.WorkflowStatusRunning
		case model.StepStatusPending:
			if status == model.WorkflowStatusSuccess {
				status = model.WorkflowStatusPending
			}
		}
	}

	return status
}

func (e *Executor) updateBuildStatusIfAllWorkflowsDone(ctx context.Context, buildID int64) {
	var workflows []*model.Workflow
	if err := e.store.GetDB().WithContext(ctx).
		Where("pipeline_id = ?", buildID).
		Find(&workflows).Error; err != nil {
		log.Error().Err(err).Int64("build_id", buildID).Msg("Failed to load workflows")
		return
	}

	if len(workflows) == 0 {
		return
	}

	hasFailedWorkflow := false
	var failedStatus model.WorkflowStatus
	var failedWorkflowID int64
	for _, wf := range workflows {
		if wf.Status == model.WorkflowStatusFailure ||
			wf.Status == model.WorkflowStatusKilled ||
			wf.Status == "error" {
			hasFailedWorkflow = true
			failedStatus = wf.Status
			failedWorkflowID = wf.ID
			log.Info().
				Int64("workflow_id", wf.ID).
				Str("workflow_name", wf.Name).
				Str("status", string(wf.Status)).
				Msg("Failed workflow detected")
			break
		}
	}

	hasRunningWorkflow := false
	for _, wf := range workflows {
		if wf.Status == model.WorkflowStatusRunning || wf.Status == model.WorkflowStatusPending {
			hasRunningWorkflow = true
			log.Debug().
				Int64("workflow_id", wf.ID).
				Str("workflow_name", wf.Name).
				Str("status", string(wf.Status)).
				Msg("Workflow still running or pending")
			break
		}
	}

	shouldUpdateBuild := false
	buildStatus := model.PipelineStatusSuccess
	isCompleted := false

	if hasFailedWorkflow {
		shouldUpdateBuild = true
		buildStatus = model.PipelineStatus(failedStatus)
		isCompleted = !hasRunningWorkflow
		log.Info().
			Int64("build_id", buildID).
			Str("status", string(buildStatus)).
			Bool("has_pending", hasRunningWorkflow).
			Msg("Updating build status due to workflow failure")
	} else if !hasRunningWorkflow {
		shouldUpdateBuild = true
		buildStatus = calculateBuildStatus(workflows)
		isCompleted = true
		log.Info().
			Int64("build_id", buildID).
			Str("status", string(buildStatus)).
			Msg("All workflows completed")
	} else {
		return
	}

	if !shouldUpdateBuild {
		return
	}

	var errorMsg string
	if hasFailedWorkflow && failedWorkflowID > 0 {
		var failedSteps []model.Step
		if err := e.store.GetDB().WithContext(ctx).
			Where("workflow_id = ? AND status IN (?, ?, ?)",
				failedWorkflowID,
				model.StepStatusError,
				model.StepStatusFailure,
				model.StepStatusKilled).
			Order("id ASC").
			Find(&failedSteps).Error; err == nil && len(failedSteps) > 0 {
			errorMsg = failedSteps[0].Error
		}
	}

	now := time.Now().Unix()
	updates := map[string]interface{}{
		"status":     buildStatus,
		"updated_at": now,
	}

	if errorMsg != "" {
		updates["error_msg"] = errorMsg
	}

	var build model.PipelineBuild
	buildLoaded := false
	if isCompleted {
		updates["finished_at"] = now
		if dbErr := e.store.GetDB().WithContext(ctx).First(&build, buildID).Error; dbErr == nil {
			buildLoaded = true
			if build.StartedAt > 0 {
				updates["duration"] = now - build.StartedAt
			}
		} else if dbErr != nil && !errors.Is(dbErr, gorm.ErrRecordNotFound) {
			log.Warn().Err(dbErr).Int64("build_id", buildID).Msg("Failed to load build for duration update")
		}
	}

	err := e.store.GetDB().WithContext(ctx).
		Model(&model.PipelineBuild{}).
		Where("id = ?", buildID).
		Updates(updates).Error
	if err != nil {
		log.Error().Err(err).Int64("build_id", buildID).Msg("Failed to update build status")
		return
	}

	if isCompleted && buildLoaded && e.cleanup != nil && build.PipelineID > 0 {
		e.cleanup.ScheduleCleanup(build.PipelineID)
	}

	logEvent := log.Info().
		Int64("build_id", buildID).
		Str("status", string(buildStatus)).
		Bool("completed", isCompleted).
		Int("total_workflows", len(workflows))

	if errorMsg != "" {
		logEvent.Str("error", errorMsg)
	}
	logEvent.Msg("Build status updated")
}

func calculateBuildStatus(workflows []*model.Workflow) model.PipelineStatus {
	status := model.PipelineStatusSuccess
	for _, wf := range workflows {
		if wf.Status == model.WorkflowStatusFailure ||
			wf.Status == model.WorkflowStatusKilled ||
			wf.Status == "error" {
			return model.PipelineStatus(wf.Status)
		}
	}
	return status
}

func (e *Executor) checkAndActivateApprovalSteps(ctx context.Context, buildID int64) {
	var approvalSteps []model.Step
	if err := e.store.GetDB().WithContext(ctx).
		Where("pipeline_id = ? AND type = ? AND status = ?", buildID, model.StepTypeApproval, model.StepStatusPending).
		Find(&approvalSteps).Error; err != nil {
		log.Error().Err(err).Int64("build_id", buildID).Msg("Failed to query approval steps")
		return
	}
	if len(approvalSteps) == 0 {
		return
	}

	var workflows []model.Workflow
	if err := e.store.GetDB().WithContext(ctx).
		Where("pipeline_id = ?", buildID).
		Find(&workflows).Error; err != nil {
		log.Error().Err(err).Int64("build_id", buildID).Msg("Failed to query workflows")
		return
	}

	workflowMap := make(map[int64]*model.Workflow)
	for i := range workflows {
		workflowMap[workflows[i].ID] = &workflows[i]
	}

	var allSteps []model.Step
	if err := e.store.GetDB().WithContext(ctx).
		Where("pipeline_id = ?", buildID).
		Find(&allSteps).Error; err != nil {
		log.Error().Err(err).Int64("build_id", buildID).Msg("Failed to query steps")
		return
	}

	stepMap := make(map[string]*model.Step)
	for i := range allSteps {
		stepMap[allSteps[i].Name] = &allSteps[i]
	}

	for _, approvalStep := range approvalSteps {
		workflow := workflowMap[approvalStep.WorkflowID]
		if workflow == nil {
			log.Warn().Int64("step_id", approvalStep.ID).Msg("Workflow not found for approval step")
			continue
		}

		if !workflowDependenciesReady(workflow, workflows) {
			continue
		}

		if !stepDependenciesReady(&approvalStep, stepMap) {
			continue
		}

		now := time.Now().Unix()
		if err := e.store.GetDB().WithContext(ctx).
			Model(&model.Step{}).
			Where("id = ?", approvalStep.ID).
			Updates(map[string]interface{}{
				"status":     model.StepStatusWaitingApproval,
				"started":    now,
				"updated_at": now,
			}).Error; err != nil {
			log.Error().Err(err).Int64("step_id", approvalStep.ID).Msg("Failed to activate approval step")
			continue
		}

		log.Info().
			Int64("step_id", approvalStep.ID).
			Str("step_name", approvalStep.Name).
			Msg("Approval step activated")

		e.updateWorkflowStatus(ctx, approvalStep.WorkflowID)

		if err := e.store.GetDB().WithContext(ctx).
			Model(&model.PipelineBuild{}).
			Where("id = ?", buildID).
			Updates(map[string]interface{}{
				"status":     model.PipelineStatusWaitingApproval,
				"updated_at": now,
			}).Error; err != nil {
			log.Error().Err(err).Int64("build_id", buildID).Msg("Failed to update build status to waiting_approval")
		}
	}
}

func workflowDependenciesReady(workflow *model.Workflow, all []model.Workflow) bool {
	if len(workflow.DependsOn) == 0 {
		return true
	}

	for _, depWorkflowName := range workflow.DependsOn {
		depWorkflow := findWorkflowByName(all, depWorkflowName)
		if depWorkflow == nil {
			log.Warn().
				Str("workflow_name", workflow.Name).
				Str("dep_workflow", depWorkflowName).
				Msg("Dependency workflow not found")
			return false
		}
		if depWorkflow.Status == model.WorkflowStatusPending || depWorkflow.Status == model.WorkflowStatusRunning {
			return false
		}
	}
	return true
}

func stepDependenciesReady(step *model.Step, stepMap map[string]*model.Step) bool {
	if len(step.DependsOn) == 0 {
		return true
	}

	for _, depStepName := range step.DependsOn {
		depStep := stepMap[depStepName]
		if depStep == nil {
			log.Warn().
				Str("approval_step", step.Name).
				Str("dep_step", depStepName).
				Msg("Dependency step not found")
			return false
		}
		if depStep.Status == model.StepStatusPending || depStep.Status == model.StepStatusRunning || depStep.Status == model.StepStatusWaitingApproval {
			return false
		}
	}
	return true
}

func findWorkflowByName(workflows []model.Workflow, name string) *model.Workflow {
	for i := range workflows {
		if workflows[i].Name == name {
			return &workflows[i]
		}
	}
	return nil
}
