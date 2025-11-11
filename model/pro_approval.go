package model

import "encoding/json"

// ApprovalStrategy 审批策略
type ApprovalStrategy string

const (
	ApprovalStrategyAny      ApprovalStrategy = "any"      // 任意一人批准即可
	ApprovalStrategyAll      ApprovalStrategy = "all"      // 所有人都需要批准
	ApprovalStrategyMajority ApprovalStrategy = "majority" // 多数人批准（>50%）
)

// ApprovalStatus 审批状态
type ApprovalStatus string

const (
	ApprovalStatusPending  ApprovalStatus = "pending"  // 等待审批
	ApprovalStatusApproved ApprovalStatus = "approved" // 已批准
	ApprovalStatusRejected ApprovalStatus = "rejected" // 已拒绝
	ApprovalStatusTimeout  ApprovalStatus = "timeout"  // 超时
	ApprovalStatusCanceled ApprovalStatus = "canceled" // 已取消
)

// ApprovalAction 审批动作
type ApprovalAction string

const (
	ApprovalActionApprove ApprovalAction = "approve" // 批准
	ApprovalActionReject  ApprovalAction = "reject"  // 拒绝
)

// PipelineApproval 流水线审批记录
type PipelineApproval struct {
	*Meta
	PipelineID int64 `json:"pipeline_id" gorm:"type:bigint;not null;index;comment:流水线ID"`
	WorkflowID int64 `json:"workflow_id" gorm:"type:bigint;not null;index;comment:工作流ID"`
	StepID     int64 `json:"step_id" gorm:"type:bigint;not null;index;comment:审批步骤ID"`
	EnvID      int64 `json:"env_id" gorm:"type:bigint;index;comment:环境ID"`
	// 兼容旧项目字段
	LegacyProjectID int64 `json:"-" gorm:"column:project_id;type:bigint;default:0;comment:兼容旧项目ID"`

	// 审批配置
	ApprovalStrategy ApprovalStrategy `json:"approval_strategy" gorm:"type:varchar(32);default:'any';comment:审批策略"`
	Approvers        []string         `json:"approvers" gorm:"serializer:json;type:json;comment:审批人列表"`
	RequiredCount    int              `json:"required_count" gorm:"type:int;comment:需要的审批数量"`
	Timeout          int64            `json:"timeout" gorm:"type:bigint;default:86400;comment:超时时间（秒）"`
	Message          string           `json:"message" gorm:"type:text;comment:审批说明"`

	// 审批状态
	Status        ApprovalStatus `json:"status" gorm:"type:varchar(32);default:'pending';index;comment:审批状态"`
	ApprovedCount int            `json:"approved_count" gorm:"type:int;default:0;comment:已批准数量"`
	RejectedCount int            `json:"rejected_count" gorm:"type:int;default:0;comment:已拒绝数量"`

	// 审批元数据
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"serializer:json;type:json;comment:审批元数据"`

	// 时间信息
	ApprovedAt int64 `json:"approved_at,omitempty" gorm:"type:bigint;comment:批准时间"`
	RejectedAt int64 `json:"rejected_at,omitempty" gorm:"type:bigint;comment:拒绝时间"`
	TimeoutAt  int64 `json:"timeout_at" gorm:"type:bigint;comment:超时时间点"`

	// 关联关系
	PipelineBuild *PipelineBuild    `json:"pipeline_build,omitempty" gorm:"-"` // PipelineID 指向 PipelineBuild.ID
	Workflow      *Workflow         `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	Step          *Step             `json:"step,omitempty" gorm:"foreignKey:StepID"`
	Records       []*ApprovalRecord `json:"records,omitempty" gorm:"foreignKey:ApprovalID"`
}

func (*PipelineApproval) TableName() string {
	return "pro_approval"
}

func (a *PipelineApproval) String() string {
	data, _ := json.MarshalIndent(a, "", "  ")
	return string(data)
}

// IsPending 是否等待审批
func (a *PipelineApproval) IsPending() bool {
	return a.Status == ApprovalStatusPending
}

// IsApproved 是否已批准
func (a *PipelineApproval) IsApproved() bool {
	switch a.ApprovalStrategy {
	case ApprovalStrategyAny:
		return a.ApprovedCount > 0
	case ApprovalStrategyAll:
		return a.ApprovedCount >= len(a.Approvers)
	case ApprovalStrategyMajority:
		return a.ApprovedCount > len(a.Approvers)/2
	default:
		return false
	}
}

// IsRejected 是否已拒绝
func (a *PipelineApproval) IsRejected() bool {
	switch a.ApprovalStrategy {
	case ApprovalStrategyAny:
		// 任意策略：如果所有人都拒绝，则拒绝
		return a.RejectedCount >= len(a.Approvers)
	case ApprovalStrategyAll:
		// 全部策略：任意一人拒绝，则拒绝
		return a.RejectedCount > 0
	case ApprovalStrategyMajority:
		// 多数策略：拒绝数量超过一半，则拒绝
		return a.RejectedCount > len(a.Approvers)/2
	default:
		return false
	}
}

// HasApprover 检查是否是审批人
func (a *PipelineApproval) HasApprover(username string) bool {
	for _, approver := range a.Approvers {
		if approver == username {
			return true
		}
	}
	return false
}

// ApprovalRecord 审批记录（具体的每一次审批操作）
type ApprovalRecord struct {
	*Meta
	ApprovalID int64          `json:"approval_id" gorm:"type:bigint;not null;index;comment:审批ID"`
	Approver   string         `json:"approver" gorm:"type:varchar(128);not null;comment:审批人"`
	Action     ApprovalAction `json:"action" gorm:"type:varchar(32);not null;comment:审批动作"`
	Comment    string         `json:"comment" gorm:"type:text;comment:审批意见"`

	// 审批时的上下文信息
	IP        string `json:"ip,omitempty" gorm:"type:varchar(64);comment:审批IP"`
	UserAgent string `json:"user_agent,omitempty" gorm:"type:varchar(512);comment:用户代理"`

	// 关联关系
	Approval *PipelineApproval `json:"approval,omitempty" gorm:"foreignKey:ApprovalID"`
}

func (*ApprovalRecord) TableName() string {
	return "pro_approval_record"
}

func (r *ApprovalRecord) String() string {
	data, _ := json.MarshalIndent(r, "", "  ")
	return string(data)
}

// PipelineApprovalSet 审批列表
type PipelineApprovalSet struct {
	Total int64               `json:"total"`
	Items []*PipelineApproval `json:"items"`
}

// PipelineApprovalFindOptions 审批查询选项
type PipelineApprovalFindOptions struct {
	ID         string
	PipelineID int64
	WorkflowID int64
	StepID     int64
	Status     ApprovalStatus
	Approver   string // 查询指定用户需要审批的记录
}
