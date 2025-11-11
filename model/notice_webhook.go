package model

import "encoding/json"

type NoticeWebhook struct {
	*Meta

	Name        string `json:"name" gorm:"type:varchar(128);not null;uniqueIndex;comment:配置名称"`
	Path        string `json:"path" gorm:"type:varchar(256);not null;uniqueIndex;comment:Webhook路径"`
	Description string `json:"description" gorm:"type:text;comment:描述"`
	Type        string `json:"type" gorm:"type:varchar(32);comment:消息类别"`
	IsActive    bool   `json:"is_active" gorm:"type:boolean;default:true;comment:是否启用"`

	Schema json.RawMessage `json:"schema" gorm:"type:json;comment:JSON Schema 定义"`
	Sample string          `json:"sample" gorm:"type:text;comment:示例Payload"`
	Secret string          `json:"secret" gorm:"type:text;comment:签名密钥"`

	TriggerCount  int64 `json:"trigger_count" gorm:"type:bigint;default:0;comment:触发次数"`
	LastTriggered int64 `json:"last_triggered" gorm:"type:bigint;comment:最后触发时间"`
}

func (*NoticeWebhook) TableName() string {
	return "notice_webhooks"
}

func (w *NoticeWebhook) String() string {
	data, _ := json.MarshalIndent(w, "", "  ")
	return string(data)
}

type NoticeWebhookSet struct {
	Total int64            `json:"total"`
	Items []*NoticeWebhook `json:"items"`
}

type NoticeWebhookFindOptions struct {
	ID     int64
	Name   string
	Path   string
	Type   string
	Active *bool
}
