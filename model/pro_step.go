package model

import "encoding/json"

// StepType 步骤类型
type StepType string

const (
	StepTypeClone    StepType = "clone"    // 克隆代码
	StepTypeService  StepType = "service"  // 服务
	StepTypePlugin   StepType = "plugin"   // 插件
	StepTypeCommand  StepType = "command"  // 单个命令
	StepTypeCommands StepType = "commands" // 多个命令
	StepTypeCache    StepType = "cache"    // 缓存
	StepTypeApproval StepType = "approval" // 审批
	StepTypeBuild    StepType = "build"    // 构建
	StepTypeDeploy   StepType = "deploy"   // 部署
)

// StepStatus 步骤状态
type StepStatus string

const (
	StepStatusPending         StepStatus = "pending"          // 等待中
	StepStatusRunning         StepStatus = "running"          // 执行中
	StepStatusSuccess         StepStatus = "success"          // 成功
	StepStatusFailure         StepStatus = "failure"          // 失败
	StepStatusKilled          StepStatus = "killed"           // 已终止
	StepStatusError           StepStatus = "error"            // 错误
	StepStatusSkipped         StepStatus = "skipped"          // 已跳过
	StepStatusWaitingApproval StepStatus = "waiting_approval" // 等待审批
	StepStatusApproved        StepStatus = "approved"         // 已批准
	StepStatusRejected        StepStatus = "rejected"         // 已拒绝
)

// FailureHandling 失败处理方式
type FailureHandling string

const (
	FailureIgnore FailureHandling = "ignore" // 忽略失败
	FailureFail   FailureHandling = "fail"   // 失败时停止
)

// Step 代表流水线中的一个步骤
// 参考 Woodpecker 的 Step 设计
type Step struct {
	*Meta
	UUID       string     `json:"uuid" gorm:"type:varchar(64);uniqueIndex;comment:步骤唯一标识"`
	PipelineID int64      `json:"pipeline_id" gorm:"type:bigint;not null;uniqueIndex:idx_pipeline_pid;comment:流水线构建记录ID(关联pro_pipeline_builds)"`
	WorkflowID int64      `json:"workflow_id" gorm:"type:bigint;not null;index;comment:工作流ID"`
	PID        int        `json:"pid" gorm:"type:int;not null;uniqueIndex:idx_pipeline_pid;comment:步骤ID"`
	PPID       int        `json:"ppid" gorm:"type:int;comment:父步骤ID"`
	Name       string     `json:"name" gorm:"type:varchar(256);not null;comment:步骤名称"`
	Type       StepType   `json:"type" gorm:"type:varchar(32);default:'commands';comment:步骤类型"`
	Status     StepStatus `json:"status" gorm:"type:varchar(32);default:'pending';index;comment:步骤状态"`
	// 兼容旧项目字段
	LegacyProjectID int64 `json:"-" gorm:"column:project_id;type:bigint;default:0;comment:兼容旧项目ID"`

	// 执行信息
	Error    string `json:"error,omitempty" gorm:"type:text;comment:错误信息"`
	ExitCode int    `json:"exit_code" gorm:"type:int;comment:退出代码"`
	Started  int64  `json:"started,omitempty" gorm:"type:bigint;comment:开始时间"`
	Finished int64  `json:"finished,omitempty" gorm:"type:bigint;comment:完成时间"`
	Duration int64  `json:"duration,omitempty" gorm:"type:bigint;comment:持续时间（秒）"`

	// 执行配置
	Image       string                 `json:"image,omitempty" gorm:"type:varchar(512);comment:Docker 镜像"`
	Commands    []string               `json:"commands,omitempty" gorm:"serializer:json;type:json;comment:执行命令"`
	Environment map[string]string      `json:"environment,omitempty" gorm:"serializer:json;type:json;comment:环境变量"`
	Secrets     []string               `json:"secrets,omitempty" gorm:"serializer:json;type:json;comment:密钥列表"`
	Settings    map[string]interface{} `json:"settings,omitempty" gorm:"serializer:json;type:json;comment:插件设置"`
	Timeout     int                    `json:"timeout,omitempty" gorm:"type:int;default:3600;comment:超时时间(秒),默认60分钟"`

	// 失败处理
	Failure FailureHandling `json:"failure" gorm:"type:varchar(32);default:'fail';comment:失败处理方式"`

	// 条件执行
	When map[string]interface{} `json:"when,omitempty" gorm:"serializer:json;type:json;comment:执行条件"`

	// Step 依赖（Woodpecker 兼容）
	DependsOn []string `json:"depends_on,omitempty" gorm:"serializer:json;type:json;comment:依赖的步骤名称列表"`

	// 审批相关（仅当 Type 为 approval 时使用）
	ApprovalRequired bool     `json:"approval_required" gorm:"default:false;comment:是否需要审批"`
	Approvers        []string `json:"approvers,omitempty" gorm:"serializer:json;type:json;comment:审批人列表"`
	ApprovedBy       string   `json:"approved_by,omitempty" gorm:"type:varchar(128);comment:批准人"`
	ApprovedAt       int64    `json:"approved_at,omitempty" gorm:"type:bigint;comment:批准时间"`
	ApprovalComment  string   `json:"approval_comment,omitempty" gorm:"type:text;comment:审批意见"`
	ApprovalMessage  string   `json:"approval_message,omitempty" gorm:"type:text;comment:审批消息"`
	RejectedBy       string   `json:"rejected_by,omitempty" gorm:"type:varchar(128);comment:拒绝人"`
	RejectedAt       int64    `json:"rejected_at,omitempty" gorm:"type:bigint;comment:拒绝时间"`
	RejectionReason  string   `json:"rejection_reason,omitempty" gorm:"type:text;comment:拒绝原因"`

	// 日志路径（日志内容存储在独立的 log_entries 表中）
	LogPath string `json:"log_path,omitempty" gorm:"type:varchar(512);comment:日志路径"`

	// 关联关系
	Workflow      *Workflow      `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	PipelineBuild *PipelineBuild `json:"pipeline_build,omitempty" gorm:"-"` // PipelineID 指向 PipelineBuild.ID，不使用外键
}

func (*Step) TableName() string {
	return "pro_step"
}

func (s *Step) String() string {
	data, _ := json.MarshalIndent(s, "", "  ")
	return string(data)
}

// Running 判断步骤是否正在运行
func (s *Step) Running() bool {
	return s.Status == StepStatusPending || s.Status == StepStatusRunning
}

// Failing 判断步骤是否失败
func (s *Step) Failing() bool {
	return s.Failure == FailureFail && (s.Status == StepStatusError || s.Status == StepStatusKilled || s.Status == StepStatusFailure)
}

// NeedsApproval 判断步骤是否需要审批
func (s *Step) NeedsApproval() bool {
	return s.Type == StepTypeApproval && s.ApprovalRequired
}

// StepSet 步骤列表
type StepSet struct {
	Total int64   `json:"total"`
	Items []*Step `json:"items"`
}

// StepFindOptions 步骤查询选项
type StepFindOptions struct {
	ID         string
	UUID       string
	PipelineID int64
	WorkflowID int64
	PID        int
	Name       string
	Type       StepType
	Status     StepStatus
}
