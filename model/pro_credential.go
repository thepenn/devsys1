package model

// Credential 凭证管理（全局共享）
type Credential struct {
	*Meta
	Name      string `json:"name" gorm:"type:varchar(128);not null;uniqueIndex;comment:凭证名称"`
	Type      string `json:"type" gorm:"type:varchar(32);not null;comment:凭证类型(git/docker/kubernetes)"`
	IsActive  bool   `json:"is_active" gorm:"default:true;comment:是否启用"`
	OwnerID   int64  `json:"owner_id" gorm:"type:bigint;comment:创建者ID"`
	OwnerName string `json:"owner_name" gorm:"type:varchar(128);comment:创建者名称"`

	// Git 凭证字段
	GitAuthType      string `json:"git_auth_type,omitempty" gorm:"type:varchar(32);comment:Git认证方式(http/ssh)"`
	GitUsername      string `json:"git_username,omitempty" gorm:"type:varchar(256);comment:Git用户名"`
	GitPassword      string `json:"git_password,omitempty" gorm:"type:text;comment:Git密码"`
	GitToken         string `json:"git_token,omitempty" gorm:"type:text;comment:Git Token"`
	GitSSHPrivateKey string `json:"git_ssh_private_key,omitempty" gorm:"type:text;comment:Git SSH私钥"`

	// Docker 凭证字段
	DockerRegistry string `json:"docker_registry,omitempty" gorm:"type:varchar(512);comment:Docker Registry地址"`
	DockerUsername string `json:"docker_username,omitempty" gorm:"type:varchar(256);comment:Docker用户名"`
	DockerPassword string `json:"docker_password,omitempty" gorm:"type:text;comment:Docker密码"`

	// Kubernetes 凭证字段
	K8sServer     string `json:"k8s_server,omitempty" gorm:"type:varchar(512);comment:K8s API Server地址"`
	K8sAuthType   string `json:"k8s_auth_type,omitempty" gorm:"type:varchar(32);comment:K8s认证方式(token/kubeconfig)"`
	K8sToken      string `json:"k8s_token,omitempty" gorm:"type:text;comment:K8s Token"`
	K8sKubeconfig string `json:"k8s_kubeconfig,omitempty" gorm:"type:text;comment:K8s Kubeconfig"`

	// 使用统计
	LastUsedAt int64 `json:"last_used_at" gorm:"type:bigint;comment:最后使用时间"`
	UseCount   int64 `json:"use_count" gorm:"type:bigint;default:0;comment:使用次数"`
}

func (*Credential) TableName() string {
	return "pro_credentials"
}

// CredentialSet 凭证列表
type CredentialSet struct {
	Total int64         `json:"total"`
	Data  []*Credential `json:"data"`
}

// CredentialFindOptions 凭证查询选项
type CredentialFindOptions struct {
	ID       int64
	Name     string
	Type     string
	OwnerID  int64
	IsActive *bool
}
