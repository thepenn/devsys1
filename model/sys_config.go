package model

import (
	"encoding/json"
	"fmt"
)

// ConfigType 配置类型枚举
type ConfigType string

const (
	ConfigTypeString ConfigType = "string" // 字符串类型
	ConfigTypeInt    ConfigType = "int"    // 整数类型
	ConfigTypeBool   ConfigType = "bool"   // 布尔类型
	ConfigTypeJSON   ConfigType = "json"   // JSON对象类型
	ConfigTypeSecret ConfigType = "secret" // 敏感信息类型（加密存储）
)

// ConfigCategory 配置分类
type ConfigCategory string

const (
	CategorySystem ConfigCategory = "system" // 系统配置
	CategoryLDAP   ConfigCategory = "ldap"   // LDAP配置
	CategoryOAuth  ConfigCategory = "oauth"  // OAuth配置
	CategoryEmail  ConfigCategory = "email"  // 邮件配置
	CategorySMS    ConfigCategory = "sms"    // 短信配置
)

type SysConfig struct {
	*Meta
	ConfigKey    string         `json:"config_key" gorm:"type:varchar(128);uniqueIndex;not null;comment:配置键"`
	ConfigName   string         `json:"config_name" gorm:"type:varchar(128);not null;comment:配置名称"`
	ConfigValue  string         `json:"config_value" gorm:"type:text;comment:配置值"`
	ConfigType   ConfigType     `json:"config_type" gorm:"type:varchar(32);default:'string';comment:配置类型"`
	Category     ConfigCategory `json:"category" gorm:"type:varchar(32);default:'system';comment:配置分类"`
	IsSystem     bool           `json:"is_system" gorm:"default:false;comment:是否系统配置"`
	IsPublic     bool           `json:"is_public" gorm:"default:false;comment:是否公开配置（前端可见）"`
	IsEncrypted  bool           `json:"is_encrypted" gorm:"default:false;comment:是否加密存储"`
	Description  string         `json:"description" gorm:"type:varchar(500);comment:配置描述"`
	DefaultValue string         `json:"default_value" gorm:"type:text;comment:默认值"`
}

// GetLDAPConfig 获取 LDAP 配置
func (c *SysConfig) GetLDAPConfig() (*LDAPConfig, error) {
	if c.ConfigType != ConfigTypeJSON {
		return nil, fmt.Errorf("配置类型不是 JSON")
	}

	var ldapConfig LDAPConfig
	if err := json.Unmarshal([]byte(c.ConfigValue), &ldapConfig); err != nil {
		return nil, fmt.Errorf("解析 LDAP 配置失败: %v", err)
	}

	return &ldapConfig, nil
}

// GetOAuthConfig 获取 OAuth 配置
func (c *SysConfig) GetOAuthConfig() (*OAuthConfig, error) {
	if c.ConfigType != ConfigTypeJSON {
		return nil, fmt.Errorf("配置类型不是 JSON")
	}

	var oauthConfig OAuthConfig
	if err := json.Unmarshal([]byte(c.ConfigValue), &oauthConfig); err != nil {
		return nil, fmt.Errorf("解析 OAuth 配置失败: %v", err)
	}

	return &oauthConfig, nil
}

// SetLDAPConfig 设置 LDAP 配置
func (c *SysConfig) SetLDAPConfig(ldapConfig *LDAPConfig) error {
	configData, err := json.Marshal(ldapConfig)
	if err != nil {
		return fmt.Errorf("序列化 LDAP 配置失败: %v", err)
	}

	c.ConfigValue = string(configData)
	c.ConfigType = ConfigTypeJSON
	c.Category = CategoryLDAP

	return nil
}

// SetOAuthConfig 设置 OAuth 配置
func (c *SysConfig) SetOAuthConfig(oauthConfig *OAuthConfig) error {
	configData, err := json.Marshal(oauthConfig)
	if err != nil {
		return fmt.Errorf("序列化 OAuth 配置失败: %v", err)
	}

	c.ConfigValue = string(configData)
	c.ConfigType = ConfigTypeJSON
	c.Category = CategoryOAuth

	return nil
}

func (*SysConfig) TableName() string {
	return "sys_config"
}

func (e *SysConfig) String() string {
	data, _ := json.MarshalIndent(e, "", "")
	return string(data)
}

type ConfigSet struct {
	Total int64        `json:"total"`
	Items []*SysConfig `json:"items"`
}

// ConfigFieldType 配置字段类型
type ConfigFieldType string

const (
	FieldTypeString   ConfigFieldType = "string"   // 字符串
	FieldTypePassword ConfigFieldType = "password" // 密码
	FieldTypeTextarea ConfigFieldType = "textarea" // 多行文本
	FieldTypeNumber   ConfigFieldType = "number"   // 数字
	FieldTypeBoolean  ConfigFieldType = "boolean"  // 布尔值
	FieldTypeSelect   ConfigFieldType = "select"   // 下拉选择
	FieldTypeJSON     ConfigFieldType = "json"     // JSON编辑器
)

// ConfigField 配置字段定义
type ConfigField struct {
	Name        string          `json:"name"`                  // 字段名称
	Type        ConfigFieldType `json:"type"`                  // 字段类型
	Label       string          `json:"label"`                 // 字段标签
	Placeholder string          `json:"placeholder,omitempty"` // 占位符
	Default     interface{}     `json:"default,omitempty"`     // 默认值
	Required    bool            `json:"required,omitempty"`    // 是否必填
	Options     []SelectOption  `json:"options,omitempty"`     // 下拉选项（仅select类型）
	Description string          `json:"description,omitempty"` // 字段描述
	MinLength   int             `json:"min_length,omitempty"`  // 最小长度
	MaxLength   int             `json:"max_length,omitempty"`  // 最大长度
	Pattern     string          `json:"pattern,omitempty"`     // 正则表达式验证
}

// SelectOption 下拉选项
type SelectOption struct {
	Label string      `json:"label"` // 选项标签
	Value interface{} `json:"value"` // 选项值
}

// ConfigTemplate 配置模板
type ConfigTemplate struct {
	Category    ConfigCategory `json:"category"`    // 配置分类
	Name        string         `json:"name"`        // 模板名称
	Description string         `json:"description"` // 模板描述
	Fields      []ConfigField  `json:"fields"`      // 字段列表
	Icon        string         `json:"icon"`        // 图标
}

// GetConfigTemplates 获取所有配置模板
func GetConfigTemplates() map[ConfigCategory]ConfigTemplate {
	return map[ConfigCategory]ConfigTemplate{
		CategorySystem: {
			Category:    CategorySystem,
			Name:        "系统配置",
			Description: "系统基础配置",
			Icon:        "el-icon-setting",
			Fields: []ConfigField{
				{Name: "site_name", Type: FieldTypeString, Label: "站点名称", Default: "DevOps管理平台", Required: true},
				{Name: "site_url", Type: FieldTypeString, Label: "站点地址", Placeholder: "https://devops.example.com", Required: true},
				{Name: "session_timeout", Type: FieldTypeNumber, Label: "会话超时(分钟)", Default: 30, Required: true},
				{Name: "max_login_attempts", Type: FieldTypeNumber, Label: "最大登录尝试次数", Default: 5, Required: true},
				{Name: "enable_registration", Type: FieldTypeBoolean, Label: "允许用户注册", Default: false},
				{Name: "default_role", Type: FieldTypeString, Label: "默认角色", Default: "user", Required: true},
			},
		},
		CategoryLDAP: {
			Category:    CategoryLDAP,
			Name:        "LDAP配置",
			Description: "LDAP认证服务器配置",
			Icon:        "el-icon-s-platform",
			Fields: []ConfigField{
				{Name: "enabled", Type: FieldTypeBoolean, Label: "启用LDAP认证", Default: false},
				{Name: "server", Type: FieldTypeString, Label: "LDAP服务器", Placeholder: "ldap.example.com", Required: true},
				{Name: "port", Type: FieldTypeNumber, Label: "端口", Default: 389, Required: true},
				{Name: "base_dn", Type: FieldTypeString, Label: "基础DN", Placeholder: "dc=example,dc=com", Required: true},
				{Name: "search_base_dn", Type: FieldTypeString, Label: "搜索基础DN", Placeholder: "ou=people,dc=example,dc=com"},
				{Name: "bind_dn", Type: FieldTypeString, Label: "绑定DN", Placeholder: "cn=admin,dc=example,dc=com", Required: true},
				{Name: "bind_password", Type: FieldTypePassword, Label: "绑定密码", Required: true},
				{Name: "user_attr", Type: FieldTypeString, Label: "用户属性", Default: "uid", Required: true},
				{Name: "email_attr", Type: FieldTypeString, Label: "邮箱属性", Default: "mail"},
				{Name: "group_attr", Type: FieldTypeString, Label: "组属性", Default: "memberOf"},
				{Name: "use_ssl", Type: FieldTypeBoolean, Label: "使用SSL/TLS", Default: false},
			},
		},
		CategoryOAuth: {
			Category:    CategoryOAuth,
			Name:        "OAuth配置",
			Description: "OAuth 2.0 认证配置",
			Icon:        "el-icon-connection",
			Fields: []ConfigField{
				{Name: "enabled", Type: FieldTypeBoolean, Label: "启用OAuth认证", Default: false},
				{Name: "provider", Type: FieldTypeSelect, Label: "OAuth提供商", Required: true,
					Options: []SelectOption{
						{Label: "GitHub", Value: "github"},
						{Label: "GitLab", Value: "gitlab"},
						{Label: "Google", Value: "google"},
						{Label: "Azure AD", Value: "azure"},
						{Label: "自定义", Value: "custom"},
					}},
				{Name: "client_id", Type: FieldTypeString, Label: "Client ID", Required: true},
				{Name: "client_secret", Type: FieldTypePassword, Label: "Client Secret", Required: true},
				{Name: "auth_url", Type: FieldTypeString, Label: "授权地址", Placeholder: "https://oauth.example.com/authorize"},
				{Name: "token_url", Type: FieldTypeString, Label: "令牌地址", Placeholder: "https://oauth.example.com/token"},
				{Name: "userinfo_url", Type: FieldTypeString, Label: "用户信息地址", Placeholder: "https://oauth.example.com/userinfo"},
				{Name: "redirect_url", Type: FieldTypeString, Label: "回调地址", Required: true},
				{Name: "scopes", Type: FieldTypeString, Label: "权限范围", Default: "openid profile email"},
			},
		},
		CategoryEmail: {
			Category:    CategoryEmail,
			Name:        "邮件配置",
			Description: "邮件服务器配置",
			Icon:        "el-icon-message",
			Fields: []ConfigField{
				{Name: "enabled", Type: FieldTypeBoolean, Label: "启用邮件服务", Default: false},
				{Name: "smtp_host", Type: FieldTypeString, Label: "SMTP服务器", Placeholder: "smtp.example.com", Required: true},
				{Name: "smtp_port", Type: FieldTypeNumber, Label: "SMTP端口", Default: 587, Required: true},
				{Name: "smtp_username", Type: FieldTypeString, Label: "SMTP用户名", Required: true},
				{Name: "smtp_password", Type: FieldTypePassword, Label: "SMTP密码", Required: true},
				{Name: "smtp_from", Type: FieldTypeString, Label: "发件人邮箱", Required: true},
				{Name: "smtp_from_name", Type: FieldTypeString, Label: "发件人名称", Default: "DevOps平台"},
				{Name: "use_tls", Type: FieldTypeBoolean, Label: "使用TLS", Default: true},
				{Name: "use_ssl", Type: FieldTypeBoolean, Label: "使用SSL", Default: false},
			},
		},
		CategorySMS: {
			Category:    CategorySMS,
			Name:        "短信配置",
			Description: "短信服务配置",
			Icon:        "el-icon-phone",
			Fields: []ConfigField{
				{Name: "enabled", Type: FieldTypeBoolean, Label: "启用短信服务", Default: false},
				{Name: "provider", Type: FieldTypeSelect, Label: "短信提供商", Required: true,
					Options: []SelectOption{
						{Label: "阿里云", Value: "aliyun"},
						{Label: "腾讯云", Value: "tencent"},
						{Label: "华为云", Value: "huawei"},
					}},
				{Name: "access_key", Type: FieldTypeString, Label: "Access Key", Required: true},
				{Name: "secret_key", Type: FieldTypePassword, Label: "Secret Key", Required: true},
				{Name: "sign_name", Type: FieldTypeString, Label: "短信签名", Required: true},
				{Name: "template_code", Type: FieldTypeString, Label: "模板代码", Required: true},
			},
		},
	}
}
