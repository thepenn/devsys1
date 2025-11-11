package model

import "encoding/json"

// PipelineStatus 流水线状态
type PipelineStatus string

const (
	PipelineStatusPending         PipelineStatus = "pending"          // 等待中
	PipelineStatusRunning         PipelineStatus = "running"          // 运行中
	PipelineStatusSuccess         PipelineStatus = "success"          // 成功
	PipelineStatusFailed          PipelineStatus = "failed"           // 失败
	PipelineStatusCancelled       PipelineStatus = "cancelled"        // 已取消
	PipelineStatusSkipped         PipelineStatus = "skipped"          // 已跳过
	PipelineStatusWaitingApproval PipelineStatus = "waiting_approval" // 等待审批
)

// PipelineTrigger 触发方式
type PipelineTrigger string

const (
	TriggerManual   PipelineTrigger = "manual"   // 手动触发
	TriggerPush     PipelineTrigger = "push"     // 代码推送
	TriggerMerge    PipelineTrigger = "merge"    // 合并请求
	TriggerSchedule PipelineTrigger = "schedule" // 定时触发
	TriggerWebhook  PipelineTrigger = "webhook"  // Webhook触发
	TriggerAPI      PipelineTrigger = "api"      // API触发
)

// Pipeline CI/CD流水线配置表（每个项目一条记录，存储项目的固定流水线配置）
type Pipeline struct {
	*Meta

	// 流水线基本信息
	Name        string `json:"name" gorm:"type:varchar(256);not null;comment:流水线名称"`
	DisplayName string `json:"display_name" gorm:"type:varchar(256);comment:显示名称"`
	Description string `json:"description" gorm:"type:text;comment:流水线描述"`
	Repository  string `json:"repository" gorm:"type:varchar(512);comment:关联代码仓库或标识"`
	Enabled     bool   `json:"enabled" gorm:"type:boolean;default:true;comment:是否启用"`
	Timeout     int    `json:"timeout" gorm:"type:int;default:3600;comment:超时时间(秒),默认60分钟"`
	// 兼容旧项目字段
	LegacyProjectID   int64  `json:"-" gorm:"column:project_id;type:bigint;default:0;comment:兼容旧项目ID"`
	LegacyProjectName string `json:"-" gorm:"column:project_name;type:varchar(128);comment:兼容旧项目名称"`

	// 流水线阶段配置（统一的 Stages，不再区分 CI/CD）
	Stages []PipelineStageConfig `json:"stages" gorm:"serializer:json;type:json;comment:流水线阶段配置"`

	// 默认变量
	Variables map[string]string `json:"variables" gorm:"serializer:json;type:json;comment:默认变量"`

	// 统计信息
	TotalExecutions int64 `json:"total_executions" gorm:"type:bigint;default:0;comment:总执行次数"`
	SuccessCount    int64 `json:"success_count" gorm:"type:bigint;default:0;comment:成功次数"`
	FailureCount    int64 `json:"failure_count" gorm:"type:bigint;default:0;comment:失败次数"`
	LastExecutedAt  int64 `json:"last_executed_at" gorm:"type:bigint;comment:最后执行时间"`

	// 关联关系
	PipelineBuilds []*PipelineBuild `json:"builds,omitempty" gorm:"foreignKey:PipelineID"` // 历史构建记录
}

// PipelineStageConfig 流水线阶段配置（兼容 Woodpecker stages）
type PipelineStageConfig struct {
	Name      string               `json:"name" yaml:"name"`                                 // 阶段名称
	Enabled   bool                 `json:"enabled,omitempty" yaml:"enabled,omitempty"`       // 是否启用（扩展字段，Woodpecker 不支持）
	DependsOn []string             `json:"depends_on,omitempty" yaml:"depends_on,omitempty"` // 依赖的阶段
	Steps     []PipelineStepConfig `json:"steps" yaml:"steps"`                               // 步骤列表（Woodpecker 兼容）
	Jobs      []PipelineJobConfig  `json:"jobs,omitempty" yaml:"jobs,omitempty"`             // 任务列表（向后兼容旧格式）
}

// PipelineStepConfig 流水线步骤配置（完全兼容 Woodpecker）
type PipelineStepConfig struct {
	Name        string                 `json:"name,omitempty" yaml:"name,omitempty"`               // 步骤名称
	Image       string                 `json:"image" yaml:"image"`                                 // 执行镜像
	Commands    []string               `json:"commands,omitempty" yaml:"commands,omitempty"`       // 执行命令
	Entrypoint  []string               `json:"entrypoint,omitempty" yaml:"entrypoint,omitempty"`   // 自定义入口点
	Environment map[string]string      `json:"environment,omitempty" yaml:"environment,omitempty"` // 环境变量
	Secrets     []string               `json:"secrets,omitempty" yaml:"secrets,omitempty"`         // 密钥列表
	Settings    map[string]interface{} `json:"settings,omitempty" yaml:"settings,omitempty"`       // 插件设置
	Volumes     []string               `json:"volumes,omitempty" yaml:"volumes,omitempty"`         // 挂载卷
	Privileged  bool                   `json:"privileged,omitempty" yaml:"privileged,omitempty"`   // 特权模式
	Pull        string                 `json:"pull,omitempty" yaml:"pull,omitempty"`               // 镜像拉取策略
	DependsOn   []string               `json:"depends_on,omitempty" yaml:"depends_on,omitempty"`   // 依赖的步骤
	When        *PipelineWhenConfig    `json:"when,omitempty" yaml:"when,omitempty"`               // 条件执行
	Failure     string                 `json:"failure,omitempty" yaml:"failure,omitempty"`         // 失败处理 (ignore)
	Timeout     int                    `json:"timeout,omitempty" yaml:"timeout,omitempty"`         // 超时时间(秒)
}

// PipelineWhenConfig 条件执行配置（Woodpecker when 语法）
type PipelineWhenConfig struct {
	Branch   interface{} `json:"branch,omitempty" yaml:"branch,omitempty"`     // 分支条件 (string, []string, or map)
	Event    interface{} `json:"event,omitempty" yaml:"event,omitempty"`       // 事件条件
	Repo     interface{} `json:"repo,omitempty" yaml:"repo,omitempty"`         // 仓库条件
	Status   []string    `json:"status,omitempty" yaml:"status,omitempty"`     // 状态条件
	Platform interface{} `json:"platform,omitempty" yaml:"platform,omitempty"` // 平台条件
	Evaluate string      `json:"evaluate,omitempty" yaml:"evaluate,omitempty"` // 表达式求值
}

// PipelineJobConfig 流水线任务配置
type PipelineJobConfig struct {
	Name     string                 `json:"name" yaml:"name"`                             // 任务名称
	Image    string                 `json:"image" yaml:"image"`                           // 执行镜像
	Commands []string               `json:"commands" yaml:"commands"`                     // 执行命令
	Env      map[string]string      `json:"env,omitempty" yaml:"env,omitempty"`           // 环境变量
	Settings map[string]interface{} `json:"settings,omitempty" yaml:"settings,omitempty"` // 其他设置
	Timeout  int                    `json:"timeout,omitempty" yaml:"timeout,omitempty"`   // 超时时间(秒),0表示使用全局默认值
}

// PipelineBuild 流水线构建记录
type PipelineBuild struct {
	*Meta
	PipelineID   int64  `json:"pipeline_id" gorm:"type:bigint;not null;index;comment:流水线ID"`
	PipelineName string `json:"pipeline_name" gorm:"type:varchar(256);comment:流水线名称"`
	BuildNumber  int    `json:"build_number" gorm:"type:int;not null;comment:构建编号"`
	// Legacy 项目字段，兼容历史数据结构（将逐步移除）
	LegacyProjectID   int64  `json:"-" gorm:"column:project_id;type:bigint;default:0;comment:兼容旧项目ID"`
	LegacyProjectName string `json:"-" gorm:"column:project_name;type:varchar(128);comment:兼容旧项目名称"`

	// 触发信息
	Trigger   PipelineTrigger `json:"trigger" gorm:"type:varchar(32);comment:触发方式"`
	TriggerBy string          `json:"trigger_by" gorm:"type:varchar(128);comment:触发人"`

	// 代码信息
	Branch       string `json:"branch" gorm:"type:varchar(128);comment:分支"`
	CommitID     string `json:"commit_id" gorm:"type:varchar(64);comment:提交ID"`
	CommitMsg    string `json:"commit_msg" gorm:"type:text;comment:提交信息"`
	CommitAuthor string `json:"commit_author" gorm:"type:varchar(128);comment:提交作者"`

	// 执行信息
	Status     PipelineStatus `json:"status" gorm:"type:varchar(32);default:'pending';comment:构建状态"`
	StartedAt  int64          `json:"started_at" gorm:"type:bigint;comment:开始时间"`
	FinishedAt int64          `json:"finished_at" gorm:"type:bigint;comment:完成时间"`
	Duration   int64          `json:"duration" gorm:"type:bigint;comment:持续时间(秒)"`

	// 结果信息
	ExitCode int    `json:"exit_code" gorm:"type:int;comment:退出码"`
	ErrorMsg string `json:"error_msg" gorm:"type:text;comment:错误信息"`

	// 制品信息
	ArtifactID  int64  `json:"artifact_id" gorm:"type:bigint;comment:制品ID"`
	ArtifactURL string `json:"artifact_url" gorm:"type:varchar(512);comment:制品URL"`
	ImageTag    string `json:"image_tag" gorm:"type:varchar(256);comment:镜像标签"`

	// 部署信息（CD 阶段）
	TargetEnv    string `json:"target_env" gorm:"type:varchar(64);comment:目标环境"`
	DeploymentID int64  `json:"deployment_id" gorm:"type:bigint;comment:部署ID"`

	// 运行时变量（可覆盖默认变量）
	Variables map[string]string `json:"variables" gorm:"serializer:json;type:json;comment:运行时变量"`

	// 关联关系
	Pipeline  *Pipeline   `json:"pipeline,omitempty" gorm:"foreignKey:PipelineID"`
	Workflows []*Workflow `json:"workflows,omitempty" gorm:"foreignKey:PipelineID"` // 实际执行的 workflows
}

// PipelineStage 流水线阶段
type PipelineStage struct {
	Name       string         `json:"name"`
	Status     PipelineStatus `json:"status"`
	StartedAt  int64          `json:"started_at"`
	FinishedAt int64          `json:"finished_at"`
	Duration   int64          `json:"duration"`
	Jobs       []PipelineJob  `json:"jobs"`
}

// PipelineJob 流水线任务
type PipelineJob struct {
	Name       string         `json:"name"`
	Status     PipelineStatus `json:"status"`
	StartedAt  int64          `json:"started_at"`
	FinishedAt int64          `json:"finished_at"`
	Duration   int64          `json:"duration"`
	Log        string         `json:"log"`
	ExitCode   int            `json:"exit_code"`
}

func (*Pipeline) TableName() string {
	return "pro_pipelines"
}

func (p *Pipeline) String() string {
	data, _ := json.MarshalIndent(p, "", "  ")
	return string(data)
}

func (*PipelineBuild) TableName() string {
	return "pro_pipeline_builds"
}

func (pb *PipelineBuild) String() string {
	data, _ := json.MarshalIndent(pb, "", "  ")
	return string(data)
}

// PipelineSet 流水线配置列表
type PipelineSet struct {
	Total int64       `json:"total"`
	Items []*Pipeline `json:"items"`
}

// PipelineBuildSet 流水线构建记录列表
type PipelineBuildSet struct {
	Total int64            `json:"total"`
	Items []*PipelineBuild `json:"items"`
}

// PipelineFindOptions 流水线配置查询选项
type PipelineFindOptions struct {
	ID      int64
	Name    string
	Enabled *bool
}

// PipelineBuildFindOptions 流水线构建记录查询选项
type PipelineBuildFindOptions struct {
	ID          int64
	PipelineID  int64
	BuildNumber int
	Status      PipelineStatus
	Trigger     PipelineTrigger
	Branch      string
	TriggerBy   string
}

// TriggerBuildRequest 触发构建请求（简化版）
type TriggerBuildRequest struct {
	PipelineID int64  `json:"pipeline_id" binding:"required"` // 流水线ID
	Branch     string `json:"branch"`                         // 分支（默认使用项目默认分支）
	CommitID   string `json:"commit_id,omitempty"`            // 提交ID（可选）

	// 部署相关参数
	TargetEnv string `json:"target_env,omitempty"` // 目标环境（可选）
	ImageTag  string `json:"image_tag,omitempty"`  // 镜像标签（可选）

	// 可选参数
	Variables map[string]string `json:"variables,omitempty"` // 覆盖默认变量
}
