package model

import (
	"encoding/json"
	"fmt"
	"strings"
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending       TaskStatus = "pending"         // 等待执行
	TaskStatusRunning       TaskStatus = "running"         // 执行中
	TaskStatusSuccess       TaskStatus = "success"         // 成功
	TaskStatusFailure       TaskStatus = "failure"         // 失败
	TaskStatusError         TaskStatus = "error"           // 错误
	TaskStatusKilled        TaskStatus = "killed"          // 已终止
	TaskStatusWaitingOnDeps TaskStatus = "waiting_on_deps" // 等待依赖
	TaskStatusSkipped       TaskStatus = "skipped"         // 已跳过（条件不满足）
)

// Task 代表一个可执行的任务单元
// 从 Step 转换而来，是 Agent 实际执行的单位
type Task struct {
	ID string `json:"id" gorm:"type:varchar(64);primaryKey;comment:任务ID"`

	// 关联信息
	PipelineID int64 `json:"pipeline_id" gorm:"type:bigint;not null;index;comment:流水线ID"`
	WorkflowID int64 `json:"workflow_id" gorm:"type:bigint;not null;index;comment:工作流ID"`
	StepID     int64 `json:"step_id" gorm:"type:bigint;not null;index;comment:步骤ID"`
	// 兼容旧项目字段
	LegacyProjectID int64 `json:"-" gorm:"column:project_id;type:bigint;default:0;comment:兼容旧项目ID"`

	// 任务信息
	PID  int    `json:"pid" gorm:"type:int;comment:任务序号"`
	Name string `json:"name" gorm:"type:varchar(256);comment:任务名称"`

	// 任务数据（Step 的序列化）
	Data []byte `json:"data" gorm:"type:longblob;comment:任务数据(Step序列化)"`

	// 标签和依赖
	Labels       map[string]string `json:"labels" gorm:"serializer:json;type:json;comment:标签(用于Agent过滤)"`
	Dependencies []string          `json:"dependencies" gorm:"serializer:json;type:json;comment:依赖的任务ID列表"`
	RunOn        []string          `json:"run_on" gorm:"serializer:json;type:json;comment:运行条件(success/failure)"`
	DepStatus    map[string]string `json:"dep_status" gorm:"serializer:json;type:json;comment:依赖状态"`

	// 执行信息
	AgentID  int64      `json:"agent_id" gorm:"type:bigint;index;comment:分配的AgentID"`
	Status   TaskStatus `json:"status" gorm:"type:varchar(32);default:'pending';index;comment:任务状态"`
	ExitCode int        `json:"exit_code" gorm:"type:int;comment:退出码"`
	Error    string     `json:"error" gorm:"type:text;comment:错误信息"`

	// 时间信息
	CreatedAt  int64 `json:"created_at" gorm:"type:bigint;comment:创建时间"`
	StartedAt  int64 `json:"started_at" gorm:"type:bigint;comment:开始时间"`
	FinishedAt int64 `json:"finished_at" gorm:"type:bigint;comment:完成时间"`
}

func (*Task) TableName() string {
	return "pro_tasks"
}

func (t *Task) String() string {
	return fmt.Sprintf("Task %s (%s) - Dependencies: %v, DepStatus: %v",
		t.ID, t.Status, t.Dependencies, t.DepStatus)
}

// ShouldRun 判断任务是否应该运行（基于依赖状态）
func (t *Task) ShouldRun() bool {
	if len(t.Dependencies) == 0 {
		return true // 无依赖，可以运行
	}

	if t.runsOnFailure() && t.runsOnSuccess() {
		return true // 无论成功失败都运行
	}

	if !t.runsOnFailure() && t.runsOnSuccess() {
		// 只在成功时运行，检查所有依赖是否成功
		for _, status := range t.DepStatus {
			if status != string(TaskStatusSuccess) {
				return false
			}
		}
		return true
	}

	if t.runsOnFailure() && !t.runsOnSuccess() {
		// 只在失败时运行，检查是否有失败的依赖
		for _, status := range t.DepStatus {
			if status == string(TaskStatusSuccess) {
				return false
			}
		}
		return true
	}

	return false
}

func (t *Task) runsOnFailure() bool {
	for _, condition := range t.RunOn {
		if condition == "failure" {
			return true
		}
	}
	return false
}

func (t *Task) runsOnSuccess() bool {
	if len(t.RunOn) == 0 {
		return true // 默认在成功时运行
	}

	for _, condition := range t.RunOn {
		if condition == "success" {
			return true
		}
	}
	return false
}

// MarshalJSON 自定义 JSON 序列化（Data 字段 base64 编码）
func (t *Task) MarshalJSON() ([]byte, error) {
	type Alias Task
	return json.Marshal(&struct {
		*Alias
		DataEncoded string `json:"data_encoded,omitempty"`
	}{
		Alias:       (*Alias)(t),
		DataEncoded: string(t.Data),
	})
}

// TaskSet 任务列表
type TaskSet struct {
	Total int64   `json:"total"`
	Items []*Task `json:"items"`
}

// QueueInfo 队列信息
type QueueInfo struct {
	Pending       []*Task `json:"pending"`
	WaitingOnDeps []*Task `json:"waiting_on_deps"`
	Running       []*Task `json:"running"`
	Stats         struct {
		Workers       int `json:"worker_count"`
		Pending       int `json:"pending_count"`
		WaitingOnDeps int `json:"waiting_on_deps_count"`
		Running       int `json:"running_count"`
	} `json:"stats"`
	Paused bool `json:"paused"`
}

func (qi *QueueInfo) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Queue Info: Pending=%d, WaitingOnDeps=%d, Running=%d, Workers=%d\n",
		qi.Stats.Pending, qi.Stats.WaitingOnDeps, qi.Stats.Running, qi.Stats.Workers))

	for _, task := range qi.Pending {
		sb.WriteString("\t" + task.String() + "\n")
	}

	for _, task := range qi.Running {
		sb.WriteString("\t" + task.String() + "\n")
	}

	return sb.String()
}

// TaskFindOptions 任务查询选项
type TaskFindOptions struct {
	ID         string
	PipelineID int64
	WorkflowID int64
	StepID     int64
	Status     TaskStatus
	AgentID    int64
}
