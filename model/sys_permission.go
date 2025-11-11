package model

import (
	"encoding/json"
)

// Permission 接口api权限
type Permission struct {
	Path        string `json:"path"             gorm:"type:varchar(255);index:idx_path_method,unique"`
	Method      string `json:"method"           gorm:"type:varchar(255);index:idx_path_method,unique"`
	Module      string `json:"module"           gorm:"type:varchar(255);comment:模块(系统管理等)"`
	Kind        string `json:"kind"             gorm:"type:varchar(255);comment:类别(系统模块下的子类别)"`
	Identity    string `json:"identity"         gorm:"type:varchar(64);primaryKey;comment:接口的唯一标识,做为和Roles的外键关联"`
	Description string `json:"description"       gorm:"type:varchar(255);comment:描述"`
}

func (*Permission) TableName() string {
	return "sys_permission"
}

func (e *Permission) String() string {
	data, _ := json.MarshalIndent(e, "", "")
	return string(data)
}

type PermissionSet struct {
	Total int64         `json:"total"`
	Items []*Permission `json:"items"`
}

type PermissionTreeNode struct {
	Label    string               `json:"label"`
	Value    string               `json:"value"`
	Children []PermissionTreeNode `json:"children,omitempty"`
}
