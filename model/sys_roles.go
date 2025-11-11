package model

import (
	"encoding/json"
)

type Role struct {
	*Meta
	Name        string        `json:"name"     gorm:"type:varchar(20);not null;unique"`
	Nickname    string        `json:"nickname"     gorm:"type:varchar(20);not null;unique"`
	Status      bool          `json:"status"       gorm:"type:boolean"`
	Description string        `json:"description"  gorm:"type:varchar(255);comment:描述"`
	Parents     []string      `json:"parents"      gorm:"serializer:json;comment:当前角色的父级角色,用于继承权限"`
	Users       []*User       `json:"users"        gorm:"many2many:sys_user_roles;foreignKey:Name;joinForeignKey:RoleName;References:Username;joinReferences:UserUsername"`
	Permissions []*Permission `json:"Permissions"    gorm:"many2many:sys_role_permissions;foreignKey:Name;joinForeignKey:RoleName;References:Identity;joinReferences:PermissionIdentity"`
}

func (*Role) TableName() string {
	return "sys_role"
}

func (r *Role) String() string {
	data, _ := json.MarshalIndent(r, "", "")
	return string(data)
}

type RoleFindOptions struct {
	ID          string
	Name        string
	Nickname    string
	Status      string
	Description string
}

type RoleRequest struct {
	Name        string   `json:"name"    binding:"required"`
	Nickname    string   `json:"nickname"    binding:"required"`
	Permissions []string `json:"permissions"   binding:"required"`
	Users       []string `json:"users"`
	Parents     []string `json:"parents"`
	Status      bool     `json:"status"`
	Description string   `json:"description"`
}

func (r *RoleRequest) Create() (*Role, error) {
	role := &Role{
		Name:        r.Name,
		Nickname:    r.Nickname,
		Status:      r.Status,
		Description: r.Description,
		Parents:     r.Parents,
		Permissions: r.GetPermission(),
		Users:       r.GetUsers(),
	}

	return role, nil
}

func (r *RoleRequest) GetPermission() (data []*Permission) {
	for _, p := range r.Permissions {
		data = append(data, &Permission{Identity: p})
	}

	return data
}

func (r *RoleRequest) GetUsers() (data []*User) {
	for _, username := range r.Users {
		data = append(data, &User{Username: username})
	}

	return
}

func (r *RoleRequest) Update(dbRole *Role) (*Role, error) {
	if r.Name != "" {
		dbRole.Name = r.Name
	}
	if dbRole.Nickname != "" {
		dbRole.Nickname = r.Nickname
	}
	if dbRole.Description != "" {
		dbRole.Description = r.Description
	}
	if len(r.Permissions) > 0 {
		dbRole.Permissions = r.GetPermission()
	}
	if len(r.Users) > 0 {
		dbRole.Users = r.GetUsers()
	}
	if len(r.Parents) > 0 {
		dbRole.Parents = r.Parents
	}
	if r.Status != dbRole.Status {
		dbRole.Status = r.Status
	}

	return dbRole, nil
}

type RoleSet struct {
	Total int64   `json:"total"`
	Items []*Role `json:"items"`
}
