package model

import (
	"encoding/json"
)

// LogEntryType 日志类型
type LogEntryType int

const (
	LogEntryStdout   LogEntryType = 0 // 标准输出
	LogEntryStderr   LogEntryType = 1 // 标准错误
	LogEntryExitCode LogEntryType = 2 // 退出码
	LogEntryMetadata LogEntryType = 3 // 元数据
	LogEntryProgress LogEntryType = 4 // 进度
)

// LogEntry 日志条目（参考 Woodpecker）
type LogEntry struct {
	*Meta  `gorm:"-" json:"-"`
	ID     int64        `json:"id" gorm:"primaryKey;autoIncrement;comment:日志ID"`
	StepID int64        `json:"step_id" gorm:"index;not null;comment:步骤ID"`
	Time   int64        `json:"time" gorm:"comment:时间戳（相对于任务开始）"`
	Line   int          `json:"line" gorm:"comment:行号"`
	Data   []byte       `json:"-" gorm:"type:longblob;comment:日志数据"` // 不直接序列化
	Type   LogEntryType `json:"type" gorm:"default:0;comment:日志类型"`
}

// MarshalJSON 自定义 JSON 序列化，将 Data 从 []byte 转为 string
func (l LogEntry) MarshalJSON() ([]byte, error) {
	type Alias LogEntry
	return json.Marshal(&struct {
		*Alias
		Data string `json:"data"`
	}{
		Alias: (*Alias)(&l),
		Data:  string(l.Data),
	})
}

// TableName 表名
func (LogEntry) TableName() string {
	return "pro_log_entries"
}

// LogEntrySet 日志条目集合
type LogEntrySet struct {
	Total int64       `json:"total"`
	Items []*LogEntry `json:"items"`
}
