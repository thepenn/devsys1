package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kuzane/devops/internal/queue"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
)

// Pipelines 流水线服务接口
type Pipelines interface {
	// Pipeline 配置管理
	Create(context.Context, *model.Pipeline) error
	Delete(context.Context, *model.Pipeline) error
	Update(context.Context, *model.Pipeline, ...string) error
	UpdateFromYaml(context.Context, int64, string) error
	UpdateVariables(context.Context, int64, map[string]string) error
	List(context.Context, *model.ListOptions) (*model.PipelineSet, error)
	Find(context.Context, *model.PipelineFindOptions) (*model.Pipeline, error)
	NameList(context.Context) ([]string, error)

	// PipelineBuild 构建管理
	TriggerBuild(context.Context, *model.TriggerBuildRequest, string) (*model.PipelineBuild, error)
	GetBuild(context.Context, int64) (*model.PipelineBuild, error)
	ListBuilds(context.Context, *model.PipelineBuildFindOptions, *model.ListOptions) (*model.PipelineBuildSet, error)
	CancelBuild(context.Context, int64) error
	ResumeAfterApproval(context.Context, int64) error
}

// PipelinesImpl 流水线服务实现
type PipelinesImpl struct {
	db              *store.DB
	queue           queue.Queue
	credentialCache *CredentialCache
}

// NewPipelines 创建流水线服务
func NewPipelines(db *store.DB, q queue.Queue, credCache *CredentialCache) Pipelines {
	return &PipelinesImpl{
		db:              db,
		queue:           q,
		credentialCache: credCache,
	}
}

// Create 创建流水线配置
func (p *PipelinesImpl) Create(ctx context.Context, pipeline *model.Pipeline) error {
	return p.db.WithContext(ctx).Create(pipeline).Error
}

// Delete 删除流水线配置
func (p *PipelinesImpl) Delete(ctx context.Context, pipeline *model.Pipeline) error {
	return p.db.WithContext(ctx).Delete(pipeline).Error
}

// Update 更新流水线配置
func (p *PipelinesImpl) Update(ctx context.Context, pipeline *model.Pipeline, fields ...string) error {
	if len(fields) > 0 {
		return p.db.WithContext(ctx).Model(pipeline).Select(fields).Updates(pipeline).Error
	}
	return p.db.WithContext(ctx).Model(pipeline).Updates(pipeline).Error
}

// UpdateFromYaml 从 YAML 配置更新流水线
func (p *PipelinesImpl) UpdateFromYaml(ctx context.Context, pipelineID int64, yamlConfig string) error {
	// 使用 yaml.v3 直接解析到结构体
	// yaml.v3 会自动生成 map[string]any 而不是 map[interface{}]interface{}
	var config struct {
		Variables map[string]string           `yaml:"variables"`
		Timeout   int                         `yaml:"timeout"`
		Stages    []model.PipelineStageConfig `yaml:"stages"`
	}

	if err := yaml.Unmarshal([]byte(yamlConfig), &config); err != nil {
		return fmt.Errorf("failed to parse yaml: %w", err)
	}

	// 调试：打印解析后的配置
	log.Debug().
		Int64("pipeline_id", pipelineID).
		Int("stages_count", len(config.Stages)).
		Msg("========== UpdateFromYaml - Parsed YAML configuration ==========")

	// 打印每个 Stage 的依赖关系
	for i, stage := range config.Stages {
		log.Debug().
			Int("stage_index", i).
			Str("stage_name", stage.Name).
			Bool("enabled", stage.Enabled).
			Strs("depends_on", stage.DependsOn).
			Interface("depends_on_raw", stage.DependsOn).
			Msg("Parsed Stage from YAML")
	}

	// 查询现有的 Pipeline 记录
	var pipeline model.Pipeline
	if err := p.db.GetDB().WithContext(ctx).First(&pipeline, pipelineID).Error; err != nil {
		return fmt.Errorf("failed to find pipeline: %w", err)
	}

	// 更新字段
	// 确保空数组不是 nil，避免 GORM 序列化错误
	if config.Stages != nil {
		// 处理 Stages 中的 nil DependsOn 字段
		for i := range config.Stages {
			if config.Stages[i].DependsOn == nil {
				log.Debug().
					Str("stage_name", config.Stages[i].Name).
					Msg("Converting nil DependsOn to empty slice")
				config.Stages[i].DependsOn = []string{}
			}
		}
		pipeline.Stages = config.Stages
	} else {
		pipeline.Stages = []model.PipelineStageConfig{}
	}

	if config.Variables != nil {
		pipeline.Variables = config.Variables
	} else {
		pipeline.Variables = make(map[string]string)
	}

	pipeline.UpdatedAt = time.Now().Unix()

	if config.Timeout > 0 {
		pipeline.Timeout = config.Timeout
	}

	// 手动序列化 JSON 字段以避免 GORM 类型转换错误
	stagesJSON, err := json.Marshal(pipeline.Stages)
	if err != nil {
		return fmt.Errorf("failed to marshal stages: %w", err)
	}

	variablesJSON, err := json.Marshal(pipeline.Variables)
	if err != nil {
		return fmt.Errorf("failed to marshal variables: %w", err)
	}

	// 使用原始 SQL 更新，避免 GORM 的类型转换问题
	result := p.db.GetDB().WithContext(ctx).Exec(`
		UPDATE pro_pipelines 
		SET stages = ?, variables = ?, timeout = ?, updated_at = ? 
		WHERE id = ?`,
		string(stagesJSON),
		string(variablesJSON),
		pipeline.Timeout,
		pipeline.UpdatedAt,
		pipelineID,
	)

	if result.Error != nil {
		return fmt.Errorf("failed to update pipeline: %w", result.Error)
	}

	return nil
}

// UpdateVariables 更新流水线变量
func (p *PipelinesImpl) UpdateVariables(ctx context.Context, pipelineID int64, variables map[string]string) error {
	// 序列化变量为 JSON
	variablesJSON, err := json.Marshal(variables)
	if err != nil {
		return fmt.Errorf("failed to marshal variables: %w", err)
	}

	// 使用原生 SQL 更新
	sql := "UPDATE pro_pipelines SET variables = ?, updated_at = ? WHERE id = ?"
	if err := p.db.GetDB().WithContext(ctx).Exec(sql, variablesJSON, time.Now().Unix(), pipelineID).Error; err != nil {
		return fmt.Errorf("failed to update variables: %w", err)
	}

	log.Info().
		Int64("pipeline_id", pipelineID).
		Interface("variables", variables).
		Msg("Pipeline variables updated successfully")

	return nil
}

// List 列出流水线配置
func (p *PipelinesImpl) List(ctx context.Context, options *model.ListOptions) (*model.PipelineSet, error) {
	var pipelines []*model.Pipeline
	var total int64

	db := p.db.GetDB().Model(&model.Pipeline{})

	// 统计总数
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页查询
	if !options.All {
		offset := (options.Page - 1) * options.PerPage
		db = db.Offset(offset).Limit(options.PerPage)
	}

	if err := db.WithContext(ctx).Find(&pipelines).Error; err != nil {
		return nil, err
	}

	return &model.PipelineSet{
		Total: total,
		Items: pipelines,
	}, nil
}

// Find 查找流水线配置
func (p *PipelinesImpl) Find(ctx context.Context, options *model.PipelineFindOptions) (*model.Pipeline, error) {
	var pipeline model.Pipeline
	db := p.db.GetDB()

	if options.ID > 0 {
		db = db.Where("id = ?", options.ID)
	}
	if options.Name != "" {
		db = db.Where("name = ?", options.Name)
	}
	if options.Enabled != nil {
		db = db.Where("enabled = ?", *options.Enabled)
	}

	if err := db.WithContext(ctx).First(&pipeline).Error; err != nil {
		return nil, err
	}

	return &pipeline, nil
}

// NameList 获取所有流水线名称列表
func (p *PipelinesImpl) NameList(ctx context.Context) (data []string, err error) {
	err = p.db.GetDB().WithContext(ctx).Model(&model.Pipeline{}).
		Where("enabled = ?", true).
		Order("name ASC").
		Pluck("name", &data).Error
	return data, err
}

// TriggerBuild 触发构建（核心方法）
func (p *PipelinesImpl) TriggerBuild(ctx context.Context, req *model.TriggerBuildRequest, triggeredBy string) (*model.PipelineBuild, error) {
	// 1. 查找流水线配置
	pipeline, err := p.Find(ctx, &model.PipelineFindOptions{
		ID: req.PipelineID,
	})
	if err != nil {
		return nil, fmt.Errorf("pipeline config not found for id %d: %w", req.PipelineID, err)
	}

	// 调试：打印从数据库读取的完整 Pipeline 配置
	log.Debug().
		Int64("pipeline_id", pipeline.ID).
		Str("pipeline_name", pipeline.Name).
		Interface("pipeline_variables", pipeline.Variables).
		Interface("stages", pipeline.Stages).
		Interface("request_variables", req.Variables).
		Msg("TriggerBuild - Complete Pipeline configuration from database-----------")

	if !pipeline.Enabled {
		return nil, errors.New("pipeline is disabled")
	}

	// 2. 设置默认值
	if triggeredBy == "" {
		triggeredBy = "system"
	}

	// 3. 创建 PipelineBuild 记录
	var build *model.PipelineBuild
	err = p.db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 获取下一个构建编号
		var maxBuildNumber int
		tx.Model(&model.PipelineBuild{}).
			Where("pipeline_id = ?", pipeline.ID).
			Select("COALESCE(MAX(build_number), 0)").
			Scan(&maxBuildNumber)

		now := time.Now().Unix()
		build = &model.PipelineBuild{
			Meta: &model.Meta{
				CreatedAt: now,
				UpdatedAt: now,
			},
			PipelineID:        pipeline.ID,
			PipelineName:      pipeline.DisplayName,
			LegacyProjectID:   pipeline.LegacyProjectID,
			LegacyProjectName: pipeline.LegacyProjectName,
			BuildNumber:       maxBuildNumber + 1,
			Trigger:           model.TriggerManual,
			TriggerBy:         triggeredBy,
			Branch:            req.Branch,
			CommitID:          req.CommitID,
			Status:            model.PipelineStatusPending,
			TargetEnv:         req.TargetEnv,
			ImageTag:          req.ImageTag,
			Variables:         p.mergeVariables(pipeline, pipeline.Variables, req.Variables, req, pipeline.Stages),
		}

		if build.PipelineName == "" {
			build.PipelineName = pipeline.Name
		}

		// 保存构建记录
		if err := tx.WithContext(ctx).Create(build).Error; err != nil {
			return err
		}

		// 更新 Pipeline 统计信息
		return tx.Model(&model.Pipeline{}).
			Where("id = ?", pipeline.ID).
			Updates(map[string]interface{}{
				"total_executions": gorm.Expr("total_executions + 1"),
				"last_executed_at": now,
			}).Error
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create build: %w", err)
	}

	// 5. 异步执行构建
	go p.executeBuild(context.Background(), build, pipeline)

	return build, nil
}

// mergeVariables 合并变量（Pipeline默认 + 运行时覆盖 + 系统变量 + 凭证变量）
func (p *PipelinesImpl) mergeVariables(
	pipeline *model.Pipeline,
	pipelineVars, runtimeVars map[string]string,
	req *model.TriggerBuildRequest,
	stages []model.PipelineStageConfig,
) map[string]string {
	vars := make(map[string]string)

	// 1. Pipeline 默认变量
	for k, v := range pipelineVars {
		vars[k] = v
	}

	// 调试：打印变量合并过程
	log.Debug().
		Interface("pipeline_vars", pipelineVars).
		Interface("runtime_vars", runtimeVars).
		Msg("mergeVariables - Before merge")

	// 2. 运行时覆盖变量
	for k, v := range runtimeVars {
		vars[k] = v
	}

	// 3. 系统注入变量
	if req.Branch != "" {
		vars["BRANCH"] = req.Branch
		vars["CI_BRANCH"] = req.Branch
		vars["CI_COMMIT_BRANCH"] = req.Branch
	}
	if req.CommitID != "" {
		vars["COMMIT_ID"] = req.CommitID
		vars["CI_COMMIT_SHA"] = req.CommitID
		vars["CI_COMMIT_ID"] = req.CommitID
	} else {
		vars["COMMIT_ID"] = ""
	}
	pipelineName := pipeline.DisplayName
	if pipelineName == "" {
		pipelineName = pipeline.Name
	}
	vars["PROJECT_NAME"] = pipelineName
	vars["PIPELINE_NAME"] = pipelineName
	if pipeline.Repository != "" {
		vars["PIPELINE_REPOSITORY"] = pipeline.Repository
	}
	vars["BUILD_NUMBER"] = fmt.Sprintf("%d", 0) // 将在构建时更新

	if req.TargetEnv != "" {
		vars["TARGET_ENV"] = req.TargetEnv
	}
	if req.ImageTag != "" {
		vars["IMAGE_TAG"] = req.ImageTag
		vars["NAMESPACE"] = req.TargetEnv // K8s namespace
	} else {
		// CI 阶段：使用 branch-commitID 或 branch-timestamp 作为 tag
		imageTag := req.Branch
		if req.CommitID != "" {
			if len(req.CommitID) > 8 {
				imageTag = req.Branch + "-" + req.CommitID[:8]
			} else {
				imageTag = req.Branch + "-" + req.CommitID
			}
		} else {
			// 如果没有 commit ID，使用时间戳
			imageTag = req.Branch + "-" + fmt.Sprintf("%d", time.Now().Unix())
		}
		vars["IMAGE_TAG"] = imageTag
	}

	// 4. 凭证变量（脱敏显示，用于前端展示）
	if p.credentialCache != nil {
		// 收集所有步骤中使用的凭证名称
		credentialNames := p.collectCredentialNames(stages)
		if len(credentialNames) > 0 {
			// 获取脱敏后的凭证变量
			credentialVars := p.credentialCache.GetSecretsForDisplay(credentialNames)
			for k, v := range credentialVars {
				vars[k] = v
			}
			log.Debug().
				Strs("credentials", credentialNames).
				Interface("credential_vars", credentialVars).
				Msg("mergeVariables - Credential variables added")
		}
	}

	// 调试：打印最终合并的变量
	log.Debug().
		Interface("final_vars", vars).
		Msg("mergeVariables - Final merged variables")

	return vars
}

// collectCredentialNames 收集所有步骤中使用的凭证名称
func (p *PipelinesImpl) collectCredentialNames(stages []model.PipelineStageConfig) []string {
	credentialsMap := make(map[string]bool)

	for _, stage := range stages {
		// 遍历 steps
		for _, step := range stage.Steps {
			for _, secret := range step.Secrets {
				credentialsMap[secret] = true
			}
		}
		// 向后兼容：遍历 jobs（Jobs 没有 Secrets 字段，跳过）
		// for _, job := range stage.Jobs {}
	}

	// 转换为切片
	credentials := make([]string, 0, len(credentialsMap))
	for name := range credentialsMap {
		credentials = append(credentials, name)
	}

	return credentials
}

// executeBuild 执行构建（异步）
// 参考 Woodpecker 的设计：一次性推送所有任务到队列，由队列系统处理依赖调度
func (p *PipelinesImpl) executeBuild(ctx context.Context, build *model.PipelineBuild, pipeline *model.Pipeline) {
	// 更新状态为 Running
	now := time.Now().Unix()
	p.db.GetDB().Model(build).Updates(map[string]interface{}{
		"status":     model.PipelineStatusRunning,
		"started_at": now,
	})

	// 创建 Workflows 和 Steps（事务中完成）
	steps, workflows, err := p.createWorkflowsAndSteps(ctx, build.ID, build, pipeline.Stages, pipeline.Timeout)
	if err != nil {
		// 直接更新 build 状态为失败
		p.db.GetDB().Model(&model.PipelineBuild{}).Where("id = ?", build.ID).Updates(map[string]interface{}{
			"status":      model.PipelineStatusFailed,
			"error_msg":   fmt.Sprintf("Failed to create workflows: %v", err),
			"finished_at": time.Now().Unix(),
			"updated_at":  time.Now().Unix(),
		})
		return
	}

	// 创建所有 Tasks（包含依赖关系）并一次性推送到队列
	if len(steps) > 0 {
		// 构建 workflow name -> ID 映射
		workflowMap := make(map[string]*model.Workflow)
		for _, wf := range workflows {
			workflowMap[wf.Name] = wf
		}

		// 构建 step name -> step 映射（用于解析 step 级别的依赖）
		stepMap := make(map[string]*model.Step)
		for _, step := range steps {
			stepMap[step.Name] = step
		}

		// 为每个 Step 创建 Task，并设置依赖关系
		var tasks []*model.Task
		for _, step := range steps {
			// 跳过审批步骤：审批步骤不需要 Agent 执行，由用户手动操作
			if step.Type == model.StepTypeApproval {
				log.Debug().
					Str("step_name", step.Name).
					Int64("step_id", step.ID).
					Msg("Skipping approval step - will be handled by manual approval")
				continue
			}

			task := p.convertStepToTask(build, step)

			var allDeps []string

			// 1. Workflow 级别的依赖
			for _, wf := range workflows {
				if wf.ID == step.WorkflowID {
					workflowDeps := p.convertWorkflowDepsToTaskDeps(wf.DependsOn, workflowMap, steps)
					allDeps = append(allDeps, workflowDeps...)
					break
				}
			}

			// 2. Step 级别的依赖（Woodpecker 兼容）
			if len(step.DependsOn) > 0 {
				for _, depStepName := range step.DependsOn {
					if depStep, exists := stepMap[depStepName]; exists {
						depTaskID := fmt.Sprintf("build-%d-step-%d", build.ID, depStep.ID)
						allDeps = append(allDeps, depTaskID)
					} else {
						log.Warn().
							Str("step", step.Name).
							Str("missing_dep", depStepName).
							Msg("Step dependency not found")
					}
				}
			}

			task.Dependencies = allDeps

			log.Debug().
				Str("task_id", task.ID).
				Str("step_name", step.Name).
				Strs("dependencies", task.Dependencies).
				Msg("Task dependencies set")

			tasks = append(tasks, task)
		}

		// 一次性推送所有任务到队列
		if len(tasks) > 0 {
			if err := p.queue.PushAtOnce(ctx, tasks); err != nil {
				// 直接更新 build 状态为失败
				p.db.GetDB().Model(&model.PipelineBuild{}).Where("id = ?", build.ID).Updates(map[string]interface{}{
					"status":      model.PipelineStatusFailed,
					"error_msg":   fmt.Sprintf("Failed to push tasks: %v", err),
					"finished_at": time.Now().Unix(),
					"updated_at":  time.Now().Unix(),
				})
				return
			}
		}
	}

	// 注意：不再需要后台监控，状态更新由 gRPC 层的 DoneTask/ErrorTask 实时触发
	// 参考 Woodpecker: Agent 通过 gRPC 报告 Step 完成时，立即更新 Workflow 和 Build 状态
}

// createWorkflowsAndSteps 创建 Workflows 和 Steps（在事务中完成）
// 返回所有 Steps 和 Workflows
func (p *PipelinesImpl) createWorkflowsAndSteps(
	ctx context.Context,
	buildID int64,
	build *model.PipelineBuild,
	stages []model.PipelineStageConfig,
	pipelineTimeout int, // Pipeline 的全局超时时间
) ([]*model.Step, []*model.Workflow, error) {
	var allSteps []*model.Step
	var allWorkflows []*model.Workflow

	err := p.db.GetDB().Transaction(func(tx *gorm.DB) error {
		now := time.Now().Unix()
		globalStepPID := 1 // 全局 step PID，跨所有 workflows

		// 遍历每个 stage
		for workflowIdx, stage := range stages {
			// 检查 stage 是否启用（我们的扩展字段）
			if !stage.Enabled && stage.Enabled != false {
				// 如果 enabled 字段未设置，默认为 true
				stage.Enabled = true
			}
			if !stage.Enabled {
				continue
			}

			// 1. 创建 Workflow
			workflow := &model.Workflow{
				Meta: &model.Meta{
					CreatedAt: now,
					UpdatedAt: now,
				},
				PipelineID: buildID,
				PID:        workflowIdx + 1,
				Name:       stage.Name,
				Status:     model.WorkflowStatusPending,
				DependsOn:  stage.DependsOn,
			}

			if err := tx.WithContext(ctx).Create(workflow).Error; err != nil {
				return fmt.Errorf("failed to create workflow %s: %w", stage.Name, err)
			}

			// 保存 workflow 到列表
			allWorkflows = append(allWorkflows, workflow)

			// 2. 处理 Steps（Woodpecker 兼容格式）
			var stepsToProcess []model.PipelineStepConfig

			// 优先使用 steps 字段（Woodpecker 格式）
			if len(stage.Steps) > 0 {
				stepsToProcess = stage.Steps
			} else if len(stage.Jobs) > 0 {
				// 向后兼容：将旧的 jobs 格式转换为 steps
				for _, job := range stage.Jobs {
					step := model.PipelineStepConfig{
						Name:        job.Name,
						Image:       job.Image,
						Commands:    job.Commands,
						Environment: job.Env,
						Settings:    job.Settings,
						Timeout:     job.Timeout,
					}
					stepsToProcess = append(stepsToProcess, step)
				}
			}

			// 3. 为该 Workflow 创建 Steps
			for _, stepConfig := range stepsToProcess {
				// 检查 when 条件（Woodpecker 兼容）
				if !p.evaluateWhenCondition(stepConfig.When, build) {
					log.Debug().
						Str("step", stepConfig.Name).
						Str("workflow", stage.Name).
						Msg("Step skipped due to when condition")
					continue
				}

				// 合并环境变量：Build variables + Step Environment
				stepEnv := make(map[string]string)
				// 首先复制 Build 的 variables
				for k, v := range build.Variables {
					stepEnv[k] = v
				}
				// 添加 Woodpecker 内置环境变量
				stepEnv["CI"] = "woodpecker"
				stepEnv["CI_COMMIT_BRANCH"] = build.Branch
				stepEnv["CI_BRANCH"] = build.Branch
				stepEnv["CI_COMMIT_SHA"] = build.CommitID
				stepEnv["CI_COMMIT_ID"] = build.CommitID
				stepEnv["CI_COMMIT_AUTHOR"] = build.CommitAuthor
				stepEnv["CI_COMMIT_MESSAGE"] = build.CommitMsg
				stepEnv["CI_REPO"] = build.PipelineName
				stepEnv["CI_BUILD_NUMBER"] = fmt.Sprintf("%d", build.BuildNumber)
				stepEnv["CI_PIPELINE_NUMBER"] = fmt.Sprintf("%d", build.BuildNumber)

				// 然后覆盖 Step 的 Environment
				for k, v := range stepConfig.Environment {
					stepEnv[k] = v
				}

				// 确定超时时间：Step 级别 > Pipeline 级别 > 默认值
				timeout := stepConfig.Timeout
				if timeout == 0 {
					timeout = pipelineTimeout
				}
				if timeout == 0 {
					timeout = 3600 // 默认60分钟
				}

				// 注入 Secrets（转换为环境变量）
				if p.credentialCache != nil && len(stepConfig.Secrets) > 0 {
					plaintextSecrets := p.credentialCache.GetSecrets(stepConfig.Secrets)
					for k, v := range plaintextSecrets {
						stepEnv[k] = v
					}
					log.Debug().
						Strs("secrets", stepConfig.Secrets).
						Int("secret_env_count", len(plaintextSecrets)).
						Msg("Secrets injected into step environment")
				}

				// 处理 Settings（包含 volumes, privileged 等）
				settings := stepConfig.Settings
				if settings == nil {
					settings = make(map[string]interface{})
				}

				envExports := extractEnvExports(settings)

				// 展开 settings 中的变量引用（${VAR} -> 实际值）
				// 参考 Woodpecker: settings 在编译阶段就被展开并转换为环境变量
				// 注意：凭证变量需要使用明文值
				settings = p.expandSettingsVariables(settings, stepEnv, stepConfig.Secrets)

				// 将 Woodpecker 的顶层字段合并到 settings
				if len(stepConfig.Volumes) > 0 {
					settings["volumes"] = stepConfig.Volumes
				}
				if stepConfig.Privileged {
					settings["privileged"] = stepConfig.Privileged
				}
				if len(stepConfig.Secrets) > 0 {
					settings["secrets"] = stepConfig.Secrets
				}

				commands := append([]string{}, stepConfig.Commands...)
				if len(envExports) > 0 {
					for _, export := range envExports {
						commands = append(commands, fmt.Sprintf("echo \"%s\" >> /workspace/.env", export))
					}
				}

				// 判断步骤类型
				stepType := model.StepTypeCommand
				if typeInterface, ok := settings["type"]; ok {
					if typeStr, ok := typeInterface.(string); ok && typeStr == "approval" {
						stepType = model.StepTypeApproval
					}
				}

				step := &model.Step{
					Meta: &model.Meta{
						CreatedAt: now,
						UpdatedAt: now,
					},
					UUID:            fmt.Sprintf("%d-%d-%d", buildID, workflow.ID, globalStepPID), // 生成唯一 UUID
					PipelineID:      buildID,
					WorkflowID:      workflow.ID,   // 关联到刚创建的 workflow
					PID:             globalStepPID, // 使用全局 PID
					Name:            stepConfig.Name,
					Type:            stepType,
					Status:          model.StepStatusPending,
					Image:           stepConfig.Image,
					Commands:        commands,
					Environment:     stepEnv,  // 使用合并后的环境变量
					Settings:        settings, // 传递 Settings（包含 volumes, privileged 等）
					Timeout:         timeout,  // 设置超时时间
					LegacyProjectID: 0,
				}

				if err := tx.WithContext(ctx).Create(step).Error; err != nil {
					return fmt.Errorf("failed to create step %s: %w", stepConfig.Name, err)
				}

				allSteps = append(allSteps, step)
				globalStepPID++ // 递增全局 PID
			}
		}

		return nil
	})

	return allSteps, allWorkflows, err
}

// evaluateWhenCondition 评估 when 条件（Woodpecker 兼容）
func (p *PipelinesImpl) evaluateWhenCondition(when *model.PipelineWhenConfig, build *model.PipelineBuild) bool {
	if when == nil {
		return true // 没有条件，默认执行
	}

	// 检查 branch 条件
	if when.Branch != nil {
		if !p.matchBranchCondition(when.Branch, build.Branch) {
			return false
		}
	}

	// 检查 event 条件
	if when.Event != nil {
		if !p.matchEventCondition(when.Event, string(build.Trigger)) {
			return false
		}
	}

	// 检查 repo 条件
	if when.Repo != nil {
		if !p.matchRepoCondition(when.Repo, build.PipelineName) {
			return false
		}
	}

	// 检查 status 条件
	if len(when.Status) > 0 {
		// Status 条件通常用于 depends_on 的步骤
		// 这里暂时返回 true，实际应该在运行时检查依赖步骤的状态
		return true
	}

	// TODO: 实现 evaluate 表达式求值
	// TODO: 实现 platform 条件

	return true
}

// matchBranchCondition 匹配分支条件
func (p *PipelinesImpl) matchBranchCondition(condition interface{}, branch string) bool {
	switch v := condition.(type) {
	case string:
		return v == branch || v == "*" || v == "**"
	case []interface{}:
		for _, item := range v {
			if str, ok := item.(string); ok && str == branch {
				return true
			}
		}
		return false
	case map[string]interface{}:
		// 支持 include/exclude 语法
		include, hasInclude := v["include"]
		exclude, hasExclude := v["exclude"]

		matched := !hasInclude // 如果没有 include，默认匹配
		if hasInclude {
			matched = p.matchBranchCondition(include, branch)
		}
		if matched && hasExclude {
			matched = !p.matchBranchCondition(exclude, branch)
		}
		return matched
	}
	return false
}

// matchEventCondition 匹配事件条件
func (p *PipelinesImpl) matchEventCondition(condition interface{}, event string) bool {
	switch v := condition.(type) {
	case string:
		return v == event
	case []interface{}:
		for _, item := range v {
			if str, ok := item.(string); ok && str == event {
				return true
			}
		}
		return false
	}
	return false
}

// matchRepoCondition 匹配仓库条件
func (p *PipelinesImpl) matchRepoCondition(condition interface{}, repo string) bool {
	switch v := condition.(type) {
	case string:
		return v == repo
	case []interface{}:
		for _, item := range v {
			if str, ok := item.(string); ok && str == repo {
				return true
			}
		}
		return false
	}
	return false
}

// convertWorkflowDepsToTaskDeps 将 Workflow 的依赖转换为 Task 的依赖
// 例如：Workflow "build" depends_on ["clone"]
// → Task "build-step-1" dependencies = ["clone-step-1", "clone-step-2", ...]
func (p *PipelinesImpl) convertWorkflowDepsToTaskDeps(
	workflowDeps []string,
	workflowMap map[string]*model.Workflow,
	allSteps []*model.Step,
) []string {
	var taskDeps []string

	// 对于每个依赖的 workflow，找到它的所有 steps
	for _, depWorkflowName := range workflowDeps {
		depWorkflow, exists := workflowMap[depWorkflowName]
		if !exists {
			continue
		}

		// 找到该 workflow 的所有 steps，并添加它们的 task ID 作为依赖
		for _, step := range allSteps {
			if step.WorkflowID == depWorkflow.ID {
				// 使用与 convertStepToTask 相同的 ID 格式
				taskID := fmt.Sprintf("build-%d-step-%d", step.PipelineID, step.ID)
				taskDeps = append(taskDeps, taskID)
			}
		}
	}

	return taskDeps
}

// convertStepToTask 将 Step 转换为 Task
func (p *PipelinesImpl) convertStepToTask(build *model.PipelineBuild, step *model.Step) *model.Task {
	// 序列化 step 数据
	stepData := []byte(step.String())

	task := &model.Task{
		ID:              fmt.Sprintf("build-%d-step-%d", build.ID, step.ID),
		PipelineID:      build.ID,
		WorkflowID:      step.WorkflowID,
		StepID:          step.ID,
		LegacyProjectID: build.LegacyProjectID,
		PID:             step.PID,
		Name:            step.Name,
		Status:          model.TaskStatusPending,
		Data:            stepData,
		Labels:          make(map[string]string),
		CreatedAt:       time.Now().Unix(),
	}

	// 添加标签
	task.Labels["pipeline_id"] = fmt.Sprintf("%d", build.PipelineID)
	task.Labels["pipeline_name"] = build.PipelineName
	task.Labels["build_number"] = fmt.Sprintf("%d", build.BuildNumber)
	task.Labels["branch"] = build.Branch
	task.Labels["triggered_by"] = build.TriggerBy

	return task
}

func (p *PipelinesImpl) expandSettingsVariables(settings map[string]interface{}, env map[string]string, secrets []string) map[string]interface{} {
	expanded := make(map[string]interface{})

	// 获取明文凭证（用于展开）
	plaintextEnv := make(map[string]string)
	for k, v := range env {
		plaintextEnv[k] = v
	}

	// 如果有 secrets，从 credentialCache 获取明文值并覆盖
	if p.credentialCache != nil && len(secrets) > 0 {
		plaintextSecrets := p.credentialCache.GetSecrets(secrets)
		for k, v := range plaintextSecrets {
			plaintextEnv[k] = v
		}
		log.Debug().
			Strs("secrets", secrets).
			Int("plaintext_count", len(plaintextSecrets)).
			Msg("expandSettingsVariables - Injected plaintext secrets")
	}

	for key, value := range settings {
		expanded[key] = p.expandValue(value, plaintextEnv)
	}

	return expanded
}

func extractEnvExports(settings map[string]interface{}) []string {
	if settings == nil {
		return nil
	}
	raw, ok := settings["env"]
	if !ok {
		return nil
	}
	delete(settings, "env")

	var exports []string
	switch v := raw.(type) {
	case []interface{}:
		for _, item := range v {
			if str := strings.TrimSpace(fmt.Sprint(item)); str != "" {
				exports = append(exports, str)
			}
		}
	case []string:
		for _, item := range v {
			if str := strings.TrimSpace(item); str != "" {
				exports = append(exports, str)
			}
		}
	case string:
		if str := strings.TrimSpace(v); str != "" {
			exports = append(exports, str)
		}
	default:
		if str := strings.TrimSpace(fmt.Sprint(v)); str != "" {
			exports = append(exports, str)
		}
	}

	return exports
}

// expandValue 递归展开值中的变量引用
func (p *PipelinesImpl) expandValue(value interface{}, env map[string]string) interface{} {
	switch v := value.(type) {
	case string:
		// 展开字符串中的变量引用
		return p.expandString(v, env)
	case []interface{}:
		// 展开数组中的每个元素
		expanded := make([]interface{}, len(v))
		for i, item := range v {
			expanded[i] = p.expandValue(item, env)
		}
		return expanded
	case []string:
		// 展开字符串数组
		expanded := make([]string, len(v))
		for i, item := range v {
			expanded[i] = p.expandString(item, env)
		}
		return expanded
	case map[string]interface{}:
		// 递归展开嵌套的 map
		expanded := make(map[string]interface{})
		for k, val := range v {
			expanded[k] = p.expandValue(val, env)
		}
		return expanded
	default:
		// 其他类型（bool, int, float 等）直接返回
		return value
	}
}

// expandString 展开字符串中的变量引用
// 支持 ${VAR} 格式
// 注意：如果变量不存在，保留原始的 ${VAR} 格式（不替换为空字符串）
// 这样可以在后续步骤中（如 gRPC NextTask）重新展开
func (p *PipelinesImpl) expandString(s string, env map[string]string) string {
	result := s
	for key, value := range env {
		placeholder := "${" + key + "}"
		// 只有当变量存在且不为空时才替换
		if value != "" && strings.Contains(result, placeholder) {
			result = strings.ReplaceAll(result, placeholder, value)
		}
	}
	return result
}

// 注意：运行时的状态更新逻辑在 internal/executor 包中由执行器处理
// 参考 Woodpecker 的实现：状态更新是事件驱动的，而不是轮询驱动的

// GetBuild 获取构建记录
func (p *PipelinesImpl) GetBuild(ctx context.Context, buildID int64) (*model.PipelineBuild, error) {
	var build model.PipelineBuild
	err := p.db.GetDB().
		Preload("Pipeline").
		Preload("Workflows").
		Preload("Workflows.Steps").
		First(&build, buildID).Error
	if err != nil {
		return nil, err
	}
	return &build, nil
}

// ListBuilds 列出构建记录
func (p *PipelinesImpl) ListBuilds(
	ctx context.Context,
	findOpts *model.PipelineBuildFindOptions,
	listOpts *model.ListOptions,
) (*model.PipelineBuildSet, error) {
	var builds []*model.PipelineBuild
	var total int64

	db := p.db.GetDB().Model(&model.PipelineBuild{})

	// 过滤条件
	if findOpts != nil {
		if findOpts.ID > 0 {
			db = db.Where("id = ?", findOpts.ID)
		}
		if findOpts.PipelineID > 0 {
			db = db.Where("pipeline_id = ?", findOpts.PipelineID)
		}
		if findOpts.BuildNumber > 0 {
			db = db.Where("build_number = ?", findOpts.BuildNumber)
		}
		if findOpts.Status != "" {
			db = db.Where("status = ?", findOpts.Status)
		}
		if findOpts.Branch != "" {
			db = db.Where("branch = ?", findOpts.Branch)
		}

		if findOpts.TriggerBy != "" {
			db = db.Where("trigger_by = ?", findOpts.TriggerBy)
		}
	}

	// 统计总数
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页查询
	if listOpts != nil && !listOpts.All {
		offset := (listOpts.Page - 1) * listOpts.PerPage
		db = db.Offset(offset).Limit(listOpts.PerPage)
	}

	// 按创建时间倒序
	db = db.Order("created_at DESC")

	// 预加载关联
	db = db.Preload("Pipeline")

	if err := db.WithContext(ctx).Find(&builds).Error; err != nil {
		return nil, err
	}

	return &model.PipelineBuildSet{
		Total: total,
		Items: builds,
	}, nil
}

// CancelBuild 取消构建
func (p *PipelinesImpl) CancelBuild(ctx context.Context, buildID int64) error {
	// 1. 获取所有正在运行的 steps
	var runningSteps []*model.Step
	if err := p.db.GetDB().Where("pipeline_id = ? AND status = ?", buildID, "running").Find(&runningSteps).Error; err != nil {
		return fmt.Errorf("failed to find running steps: %w", err)
	}

	// 2. 从队列中取消正在运行的任务（通过 task_id）
	if queue, ok := p.queue.(interface {
		CancelTask(ctx context.Context, taskID string) error
	}); ok {
		for _, step := range runningSteps {
			taskID := fmt.Sprintf("build-%d-step-%d", buildID, step.ID)
			if err := queue.CancelTask(ctx, taskID); err != nil {
				log.Error().Err(err).Str("task_id", taskID).Msg("Failed to cancel task in queue")
			} else {
				log.Info().Str("task_id", taskID).Msg("Task cancelled in queue")
			}
		}
	}

	// 3. 更新数据库状态
	err := p.db.GetDB().Transaction(func(tx *gorm.DB) error {
		// 更新构建状态
		if err := tx.Model(&model.PipelineBuild{}).
			Where("id = ? AND status IN ?", buildID, []string{"pending", "running"}).
			Updates(map[string]interface{}{
				"status":      model.PipelineStatusCancelled,
				"finished_at": time.Now().Unix(),
			}).Error; err != nil {
			return err
		}

		// 取消所有未完成的 workflows
		if err := tx.Model(&model.Workflow{}).
			Where("pipeline_id = ? AND status IN ?", buildID, []string{"pending", "running"}).
			Update("status", model.WorkflowStatusKilled).Error; err != nil {
			return err
		}

		// 取消所有未完成的 steps
		return tx.Model(&model.Step{}).
			Where("pipeline_id = ? AND status IN ?", buildID, []string{"pending", "running"}).
			Update("status", model.StepStatusKilled).Error
	})

	if err != nil {
		return err
	}

	log.Info().Int64("build_id", buildID).Msg("Build cancelled successfully")
	return nil
}

// ResumeAfterApproval 审批通过后恢复构建
func (p *PipelinesImpl) ResumeAfterApproval(ctx context.Context, buildID int64) error {
	// 获取构建记录
	build, err := p.GetBuild(ctx, buildID)
	if err != nil {
		return fmt.Errorf("failed to get build: %w", err)
	}

	// 检查状态
	if build.Status != model.PipelineStatusWaitingApproval {
		return fmt.Errorf("build is not waiting for approval, current status: %s", build.Status)
	}

	// 更新状态为 Running
	if err := p.db.GetDB().Model(&model.PipelineBuild{}).
		Where("id = ?", buildID).
		Updates(map[string]interface{}{
			"status":     model.PipelineStatusRunning,
			"updated_at": time.Now().Unix(),
		}).Error; err != nil {
		return err
	}

	// 继续执行剩余的 steps
	// 查找所有等待审批的 steps，更新为 pending，然后推送到队列
	var pendingSteps []*model.Step
	if err := p.db.GetDB().
		Where("pipeline_id = ? AND status = ?", buildID, model.StepStatusWaitingApproval).
		Find(&pendingSteps).Error; err != nil {
		return err
	}

	// 更新 steps 状态并推送到队列
	if len(pendingSteps) > 0 {
		tasks := make([]*model.Task, 0, len(pendingSteps))
		for _, step := range pendingSteps {
			// 更新 step 状态
			step.Status = model.StepStatusPending
			if err := p.db.GetDB().Save(step).Error; err != nil {
				return err
			}

			// 创建 task
			task := p.convertStepToTask(build, step)
			tasks = append(tasks, task)
		}

		// 推送到队列
		if err := p.queue.PushAtOnce(ctx, tasks); err != nil {
			return fmt.Errorf("failed to push tasks: %w", err)
		}
	}

	return nil
}
