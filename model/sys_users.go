package model

import (
	"encoding/json"
)

/*
   users.go 定义用户管理操作的对象(需要Permission的接口使用的struct)
*/

type User struct {
	*Meta
	Username    string  `json:"username"        gorm:"type:varchar(50);not null;unique;comment:用户名"`
	Password    string  `json:"-"               gorm:"type:varchar(255);column:password;not null;comment:用户密码"`
	Nickname    string  `json:"nickname"        gorm:"type:varchar(50);comment:中文名"`
	Email       string  `json:"email"           gorm:"type:varchar(100);not null;unique;comment:邮箱"`
	Phone       string  `json:"phone"           gorm:"type:varchar(15);comment:手机号"`
	Status      bool    `json:"status"          gorm:"type:boolean;default:true;comment:状态"`
	Description string  `json:"description"     gorm:"type:varchar(255);comment:描述"`
	UserSource  string  `json:"user_source"     gorm:"type:varchar(20);default:'local';comment:用户来源(local/ldap/oauth)"`
	ExternalID  string  `json:"external_id"     gorm:"type:varchar(100);comment:外部系统用户ID"`
	LastLoginAt int64   `json:"last_login_at" gorm:"type:bigint;comment:最后登录时间"`
	Roles       []*Role `json:"roles"           gorm:"many2many:sys_user_roles;foreignKey:Username;joinForeignKey:UserUsername;References:Name;joinReferences:RoleName"`
}

func (u *User) String() string {
	data, _ := json.MarshalIndent(u, "", "")
	return string(data)
}

func (*User) TableName() string {
	return "sys_user"
}

type UserSet struct {
	Total int64   `json:"total"`
	Items []*User `json:"items"`
}

// UserRequest 创建/更新
type UserRequest struct {
	Username    string   `json:"username"    binding:"required"`
	Nickname    string   `json:"nickname"    binding:"required"`
	Email       string   `json:"email"       binding:"required"`
	Phone       string   `json:"phone"       binding:"required"`
	Roles       []string `json:"roles"`
	Password    string   `json:"password"`
	Status      bool     `json:"status"`
	Description string   `json:"description"`
}

func (u *UserRequest) Create() (*User, error) {
	user := &User{
		Username:    u.Username,
		Password:    u.Password,
		Nickname:    u.Nickname,
		Email:       u.Email,
		Phone:       u.Phone,
		Status:      true,
		Description: u.Description,
		Roles:       u.GetRoles(),
	}

	return user, nil
}

func (u *UserRequest) GetRoles() (data []*Role) {
	for _, name := range u.Roles {
		data = append(data, &Role{Name: name})
	}

	return
}

func (u *UserRequest) Update(dbUser *User) (*User, error) {
	if u.Username != "" {
		dbUser.Username = u.Username
	}
	if u.Password != "" {
		dbUser.Password = u.Password
	}
	if u.Nickname != "" {
		dbUser.Nickname = u.Nickname
	}
	if u.Email != "" {
		dbUser.Email = u.Email
	}
	if u.Phone != "" {
		dbUser.Phone = u.Phone
	}
	if u.Roles != nil {
		dbUser.Roles = u.GetRoles()
	}
	if u.Status != dbUser.Status {
		dbUser.Status = u.Status
	}
	if u.Description != "" {
		dbUser.Description = u.Description
	}

	return dbUser, nil
}

// UserFindOptions 查询详情选项
type UserFindOptions struct {
	ID         string
	Username   string
	Email      string
	Token      string
	ExternalID string
	UserSource string
}

// ResetPasswordRequest 重置密码
type ResetPasswordRequest struct {
	UserID      string `json:"user_id" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
