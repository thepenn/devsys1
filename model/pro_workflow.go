package model

import "encoding/json"

// WorkflowStatus workflow 状态
type WorkflowStatus string

const (
	WorkflowStatusPending WorkflowStatus = "pending" // 等待中
	WorkflowStatusRunning WorkflowStatus = "running" // 执行中
	WorkflowStatusSuccess WorkflowStatus = "success" // 成功
	WorkflowStatusFailure WorkflowStatus = "failure" // 失败
	WorkflowStatusKilled  WorkflowStatus = "killed"  // 已终止
	WorkflowStatusError   WorkflowStatus = "error"   // 错误
	WorkflowStatusSkipped WorkflowStatus = "skipped" // 已跳过
)

// Workflow 代表流水线中的一个工作流（Stage）
// 参考 Woodpecker 的 Workflow 设计
type Workflow struct {
	*Meta
	PipelineID int64          `json:"pipeline_id" gorm:"type:bigint;not null;uniqueIndex:idx_pipeline_pid;comment:流水线构建记录ID(关联pro_pipeline_builds)"`
	PID        int            `json:"pid" gorm:"type:int;not null;uniqueIndex:idx_pipeline_pid;comment:流程ID"`
	Name       string         `json:"name" gorm:"type:varchar(256);not null;comment:工作流名称"`
	Status     WorkflowStatus `json:"status" gorm:"type:varchar(32);default:'pending';index;comment:工作流状态"`
	Error      string         `json:"error,omitempty" gorm:"type:text;comment:错误信息"`

	// 执行信息
	Started  int64 `json:"started,omitempty" gorm:"type:bigint;comment:开始时间"`
	Finished int64 `json:"finished,omitempty" gorm:"type:bigint;comment:完成时间"`
	Duration int64 `json:"duration,omitempty" gorm:"type:bigint;comment:持续时间（秒）"`

	// 执行环境
	AgentID  int64             `json:"agent_id,omitempty" gorm:"type:bigint;comment:执行代理ID"`
	Platform string            `json:"platform,omitempty" gorm:"type:varchar(128);comment:执行平台"`
	Environ  map[string]string `json:"environ,omitempty" gorm:"serializer:json;type:json;comment:环境变量"`

	// 依赖关系
	DependsOn []string `json:"depends_on,omitempty" gorm:"serializer:json;type:json;comment:依赖的工作流"`
	RunsOn    []string `json:"runs_on,omitempty" gorm:"serializer:json;type:json;comment:运行条件"`

	// 关联的步骤
	Steps []*Step `json:"steps,omitempty" gorm:"foreignKey:WorkflowID"`

	// 关联关系（PipelineID 指向 PipelineBuild.ID，不是 Pipeline.ID）
	PipelineBuild *PipelineBuild `json:"pipeline_build,omitempty" gorm:"-"` // 不使用外键，避免跨表引用问题
}

func (*Workflow) TableName() string {
	return "pro_workflow"
}

func (w *Workflow) String() string {
	data, _ := json.MarshalIndent(w, "", "  ")
	return string(data)
}

// Running 判断工作流是否正在运行
func (w *Workflow) Running() bool {
	return w.Status == WorkflowStatusPending || w.Status == WorkflowStatusRunning
}

// Failing 判断工作流是否失败
func (w *Workflow) Failing() bool {
	return w.Status == WorkflowStatusError || w.Status == WorkflowStatusKilled || w.Status == WorkflowStatusFailure
}

// WorkflowSet 工作流列表
type WorkflowSet struct {
	Total int64       `json:"total"`
	Items []*Workflow `json:"items"`
}

// WorkflowFindOptions 工作流查询选项
type WorkflowFindOptions struct {
	ID         string
	PipelineID int64
	PID        int
	Name       string
	Status     WorkflowStatus
}
