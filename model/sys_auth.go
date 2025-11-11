package model

import (
	"time"
)

// AuthProvider 认证提供者类型
type AuthProvider string

const (
	AuthProviderLocal AuthProvider = "local"
	AuthProviderLDAP  AuthProvider = "ldap"
	AuthProviderOAuth AuthProvider = "oauth"
)

// OAuthProvider OAuth 提供者类型
type OAuthProvider string

const (
	OAuthProviderGitHub    OAuthProvider = "github"
	OAuthProviderGitLab    OAuthProvider = "gitlab"
	OAuthProviderGoogle    OAuthProvider = "google"
	OAuthProviderMicrosoft OAuthProvider = "microsoft"
)

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	AuthType string `json:"auth_type,omitempty"` // 认证类型：local, ldap, github, gitlab, google
}

// OAuthLoginRequest OAuth 登录请求
type OAuthLoginRequest struct {
	Provider    string `json:"provider" binding:"required"` // github, gitlab, google 等
	Code        string `json:"code" binding:"required"`     // OAuth 授权码
	State       string `json:"state,omitempty"`             // 状态参数
	RedirectURI string `json:"redirect_uri,omitempty"`      // 回调地址
}

// LoginResponse 登录响应
type LoginResponse struct {
	User         *User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// TokenResponse Token 响应
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Provider    AuthProvider `json:"provider"` // 认证提供者
	Enabled     bool         `json:"enabled"`  // 是否启用
	Priority    int          `json:"priority"` // 优先级
	Config      interface{}  `json:"config"`   // 具体配置
	OAuthConfig *OAuthConfig `json:"oauth_config,omitempty"`
	LDAPConfig  *LDAPConfig  `json:"ldap_config,omitempty"`
}

// OAuthConfig OAuth 配置
type OAuthConfig struct {
	Provider     OAuthProvider `json:"provider"`
	ClientID     string        `json:"client_id"`
	ClientSecret string        `json:"client_secret"`
	RedirectURI  string        `json:"redirect_uri"`
	Scopes       []string      `json:"scopes"`
	AuthURL      string        `json:"auth_url"`
	TokenURL     string        `json:"token_url"`
	UserInfoURL  string        `json:"user_info_url"`
}

// LDAPConfig LDAP 配置
type LDAPConfig struct {
	Server       string `json:"server"`         // LDAP 服务器地址
	Port         int    `json:"port"`           // 端口
	BaseDN       string `json:"base_dn"`        // 基础 DN
	SearchBaseDN string `json:"search_base_dn"` // 用户搜索基础 DN
	BindDN       string `json:"bind_dn"`        // 绑定 DN
	Password     string `json:"password"`       // 绑定密码
	UserAttr     string `json:"user_attr"`      // 用户属性
	EmailAttr    string `json:"email_attr"`     // 邮箱属性
	GroupAttr    string `json:"group_attr"`     // 组属性
}

// OAuthUserInfo OAuth 用户信息
type OAuthUserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Provider string `json:"provider"`
}

// UserSession 用户会话（每个用户只维护一个会话记录）
type UserSession struct {
	*Meta
	UserID       string    `json:"user_id" gorm:"type:varchar(50);not null;uniqueIndex;comment:用户ID"`
	Username     string    `json:"username" gorm:"type:varchar(50);not null;comment:用户名"`
	AccessToken  string    `json:"access_token" gorm:"type:varchar(500);not null;comment:访问令牌"`
	RefreshToken string    `json:"refresh_token" gorm:"type:varchar(500);comment:刷新令牌"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"type:datetime;not null;comment:过期时间"`
	UserAgent    string    `json:"user_agent" gorm:"type:varchar(500);comment:用户代理"`
	IPAddress    string    `json:"ip_address" gorm:"type:varchar(50);comment:IP地址"`
	LastLoginAt  time.Time `json:"last_login_at" gorm:"type:datetime;comment:最后登录时间"`
	IsActive     bool      `json:"is_active" gorm:"type:boolean;default:true;comment:是否活跃"`
	AuthProvider string    `json:"auth_provider" gorm:"type:varchar(20);comment:认证提供者"`
}

func (s *UserSession) TableName() string {
	return "sys_user_session"
}
