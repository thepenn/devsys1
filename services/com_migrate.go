package services

import (
	"context"
	"fmt"

	"github.com/kuzane/devops/internal/queue"
	"github.com/kuzane/devops/model"
)

// Services 整合所有服务接口
type Services struct {
	Users       Users
	User        User
	Roles       Roles
	Configs     Configs
	Permissions Permissions
	RBAC        RBAC
	RSA         RSAService
	Auth        Auth
	Token       TokenService

	Pipelines Pipelines

	// CI/CD 流水线相关服务
	Workflows       Workflows
	Steps           Steps
	StepApproval    ApprovalService  // 步骤审批服务
	Credentials     Credentials      // 凭证管理
	CredentialCache *CredentialCache // 凭证缓存
	Logs            Logs             // 日志服务
	Queue           queue.Queue      // 任务队列
	NoticeWebhooks  NoticeWebhooks   // 通用 Webhook 配置
}

// AutoMigrate 自动创建数据库表
func (s *Services) AutoMigrate(ctx context.Context) error {
	db := s.Users.(*UsersImpl).db.GetDB()

	// 需要迁移的模型列表
	models := []interface{}{
		&model.User{},
		&model.Role{},
		&model.SysConfig{},
		&model.Permission{},
		&model.UserSession{},

		// CI/CD 流水线相关模型
		&model.Pipeline{},      // 流水线配置
		&model.PipelineBuild{}, // 流水线构建记录
		&model.Workflow{},
		&model.Step{},
		&model.Task{},
		&model.PipelineApproval{},
		&model.ApprovalRecord{},
		&model.Credential{},    // 凭证管理
		&model.LogEntry{},      // 日志条目（独立表）
		&model.NoticeWebhook{}, // 通用 Webhook
	}

	// 执行自动迁移
	if err := db.WithContext(ctx).AutoMigrate(models...); err != nil {
		return fmt.Errorf("auto migrate failed: %w", err)
	}

	// 兼容旧版本字段（删除 Project 依赖后，将项目字段设置为可空/默认值）
	compatQueries := []string{
		"ALTER TABLE pro_pipelines MODIFY COLUMN project_id BIGINT NULL DEFAULT 0",
		"ALTER TABLE pro_pipelines MODIFY COLUMN project_name VARCHAR(128) NULL",
		"ALTER TABLE pro_pipelines DROP INDEX idx_pro_pipelines_project_id",
		"ALTER TABLE pro_pipeline_builds MODIFY COLUMN project_id BIGINT NULL DEFAULT 0",
		"ALTER TABLE pro_pipeline_builds MODIFY COLUMN project_name VARCHAR(128) NULL",
		"ALTER TABLE pro_step MODIFY COLUMN project_id BIGINT NULL DEFAULT 0",
		"ALTER TABLE pro_tasks MODIFY COLUMN project_id BIGINT NULL DEFAULT 0",
		"ALTER TABLE pro_approval MODIFY COLUMN project_id BIGINT NULL DEFAULT 0",
	}
	for _, query := range compatQueries {
		if err := db.Exec(query).Error; err != nil {
			// 忽略兼容性 SQL 错误（例如列/索引不存在）
			continue
		}
	}

	return nil
}

// InitDefaultData 初始化默认数据
func (s *Services) InitDefaultData(ctx context.Context) error {
	// 初始化默认配置
	defaultConfigs := []*model.SysConfig{
		{
			ConfigKey:   SystemNameKey,
			ConfigName:  "系统名称",
			ConfigValue: "DevOps Platform",
			ConfigType:  model.ConfigTypeString,
			Category:    model.CategorySystem,
			IsSystem:    true,
			IsPublic:    true,
			Description: "系统名称配置",
		},
		{
			ConfigKey:   SystemVersionKey,
			ConfigName:  "系统版本",
			ConfigValue: "1.0.0",
			ConfigType:  model.ConfigTypeString,
			Category:    model.CategorySystem,
			IsSystem:    true,
			IsPublic:    true,
			Description: "系统版本配置",
		},
	}

	// 批量设置默认配置
	for _, config := range defaultConfigs {
		if err := s.Configs.Set(ctx, config); err != nil {
			return fmt.Errorf("init default config failed: %w", err)
		}
	}

	return nil
}

// Init 初始化服务（包含数据库迁移和默认数据）
func (s *Services) Init(ctx context.Context) error {
	// 自动迁移数据库表
	if err := s.AutoMigrate(ctx); err != nil {
		return fmt.Errorf("auto migrate failed: %w", err)
	}

	// 初始化默认数据
	if err := s.InitDefaultData(ctx); err != nil {
		return fmt.Errorf("init default data failed: %w", err)
	}

	// 初始化RBAC权限
	if err := s.RBAC.InitRBAC(ctx); err != nil {
		return fmt.Errorf("init rbac failed: %w", err)
	}

	// 初始化RSA服务
	if err := s.RSA.Init(); err != nil {
		return fmt.Errorf("init rsa failed: %w", err)
	}

	// 初始化JWT配置
	if err := InitJWTConfig(s.Configs); err != nil {
		return fmt.Errorf("init jwt config failed: %w", err)
	}

	// 预加载系统配置到内存
	if err := s.Configs.PreloadConfigs(ctx); err != nil {
		return fmt.Errorf("preload configs failed: %w", err)
	}

	return nil
}
