package services

import (
	"context"
	"errors"
	"time"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"gorm.io/gorm"
)

// Credentials 凭证管理服务接口
type Credentials interface {
	Create(ctx context.Context, credential *model.Credential) error
	Update(ctx context.Context, credential *model.Credential, selectFields ...string) error
	Delete(ctx context.Context, credential *model.Credential) error
	Find(ctx context.Context, opts *model.CredentialFindOptions) (*model.Credential, error)
	List(ctx context.Context, opts *model.ListOptions) (*model.CredentialSet, error)
}

type CredentialsImpl struct {
	db  *store.DB
	rsa RSAService
}

func NewCredentials(db *store.DB, rsa RSAService) Credentials {
	return &CredentialsImpl{
		db:  db,
		rsa: rsa,
	}
}

// Create 创建凭证
func (c *CredentialsImpl) Create(ctx context.Context, credential *model.Credential) error {
	// 检查凭证名称是否已存在
	var count int64
	if err := c.db.GetDB().Model(&model.Credential{}).Where("name = ?", credential.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("凭证名称已存在")
	}

	// 加密敏感字段并收集需要保存的字段
	fieldsToSave := []string{"name", "type", "is_active", "created_by", "updated_by", "created_at", "updated_at"}

	// 根据凭证类型，先解密前端传来的密码（得到明文），再加密存储
	switch credential.Type {
	case "git":
		fieldsToSave = append(fieldsToSave, "git_auth_type")
		switch credential.GitAuthType {
		case "http":
			fieldsToSave = append(fieldsToSave, "git_username", "git_password")
			if credential.GitPassword != "" {
				plainPassword, err := c.rsa.Decrypt(credential.GitPassword)
				if err != nil {
					return errors.New("解密前端传来的 Git 密码失败: " + err.Error())
				}
				credential.GitPassword, err = c.rsa.Encrypt(plainPassword)
				if err != nil {
					return errors.New("加密 Git 密码失败: " + err.Error())
				}
			}
		case "token":
			fieldsToSave = append(fieldsToSave, "git_username", "git_token")
			if credential.GitToken != "" {
				plainToken, err := c.rsa.Decrypt(credential.GitToken)
				if err != nil {
					return errors.New("解密前端传来的 Git Token 失败: " + err.Error())
				}
				credential.GitToken, err = c.rsa.Encrypt(plainToken)
				if err != nil {
					return errors.New("加密 Git Token 失败: " + err.Error())
				}
			}
		case "ssh":
			fieldsToSave = append(fieldsToSave, "git_ssh_private_key")
			if credential.GitSSHPrivateKey != "" {
				plainKey, err := c.rsa.Decrypt(credential.GitSSHPrivateKey)
				if err != nil {
					return errors.New("解密前端传来的 Git SSH 私钥失败: " + err.Error())
				}
				credential.GitSSHPrivateKey, err = c.rsa.Encrypt(plainKey)
				if err != nil {
					return errors.New("加密 Git SSH 私钥失败: " + err.Error())
				}
			}
		}

	case "docker":
		fieldsToSave = append(fieldsToSave, "docker_registry", "docker_username", "docker_password")
		if credential.DockerPassword != "" {
			// 1. 先解密前端传来的密码
			plainPassword, err := c.rsa.Decrypt(credential.DockerPassword)
			if err != nil {
				return errors.New("解密前端传来的 Docker 密码失败: " + err.Error())
			}
			// 2. 再加密存储到数据库
			credential.DockerPassword, err = c.rsa.Encrypt(plainPassword)
			if err != nil {
				return errors.New("加密 Docker 密码失败: " + err.Error())
			}
		}

	case "kubernetes":
		fieldsToSave = append(fieldsToSave, "k8s_server", "k8s_auth_type")
		if credential.K8sAuthType == "token" {
			fieldsToSave = append(fieldsToSave, "k8s_token")
			if credential.K8sToken != "" {
				// 1. 先解密前端传来的 Token
				plainToken, err := c.rsa.Decrypt(credential.K8sToken)
				if err != nil {
					return errors.New("解密前端传来的 K8s Token 失败: " + err.Error())
				}
				// 2. 再加密存储到数据库
				credential.K8sToken, err = c.rsa.Encrypt(plainToken)
				if err != nil {
					return errors.New("加密 K8s Token 失败: " + err.Error())
				}
			}
		} else if credential.K8sAuthType == "kubeconfig" {
			fieldsToSave = append(fieldsToSave, "k8s_kubeconfig")
			if credential.K8sKubeconfig != "" {
				// 1. 先解密前端传来的 Kubeconfig
				plainConfig, err := c.rsa.Decrypt(credential.K8sKubeconfig)
				if err != nil {
					return errors.New("解密前端传来的 K8s Kubeconfig 失败: " + err.Error())
				}
				// 2. 再加密存储到数据库
				credential.K8sKubeconfig, err = c.rsa.Encrypt(plainConfig)
				if err != nil {
					return errors.New("加密 K8s Kubeconfig 失败: " + err.Error())
				}
			}
		}
	}

	now := time.Now().Unix()
	credential.Meta = &model.Meta{
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 只保存指定字段，其他字段保持 NULL
	return c.db.GetDB().WithContext(ctx).Select(fieldsToSave).Create(credential).Error
}

// Update 更新凭证
func (c *CredentialsImpl) Update(ctx context.Context, credential *model.Credential, selectFields ...string) error {
	// 如果没有指定字段，根据凭证类型自动确定需要更新的字段
	if len(selectFields) == 0 {
		selectFields = []string{"name", "type", "is_active", "updated_by", "updated_at"}

		// 根据凭证类型，只更新相关字段
		switch credential.Type {
		case "git":
			selectFields = append(selectFields, "git_auth_type")
			switch credential.GitAuthType {
			case "http":
				selectFields = append(selectFields, "git_username")
				if credential.GitPassword != "" {
					selectFields = append(selectFields, "git_password")
				}
			case "token":
				selectFields = append(selectFields, "git_username")
				if credential.GitToken != "" {
					selectFields = append(selectFields, "git_token")
				}
			case "ssh":
				selectFields = append(selectFields, "git_ssh_private_key")
			}

		case "docker":
			selectFields = append(selectFields, "docker_registry", "docker_username", "docker_password")

		case "kubernetes":
			selectFields = append(selectFields, "k8s_server", "k8s_auth_type")
			if credential.K8sAuthType == "token" {
				selectFields = append(selectFields, "k8s_token")
			} else if credential.K8sAuthType == "kubeconfig" {
				selectFields = append(selectFields, "k8s_kubeconfig")
			}
		}
	}

	// Git 凭证
	if credential.GitPassword != "" {
		// 1. 先解密前端传来的密码
		plainPassword, err := c.rsa.Decrypt(credential.GitPassword)
		if err != nil {
			return errors.New("解密前端传来的 Git 密码失败: " + err.Error())
		}
		// 2. 再加密存储到数据库
		credential.GitPassword, err = c.rsa.Encrypt(plainPassword)
		if err != nil {
			return errors.New("加密 Git 密码失败: " + err.Error())
		}
	}
	if credential.GitToken != "" {
		plainToken, err := c.rsa.Decrypt(credential.GitToken)
		if err != nil {
			return errors.New("解密前端传来的 Git Token 失败: " + err.Error())
		}
		credential.GitToken, err = c.rsa.Encrypt(plainToken)
		if err != nil {
			return errors.New("加密 Git Token 失败: " + err.Error())
		}
	}
	if credential.GitSSHPrivateKey != "" {
		// 1. 先解密前端传来的 SSH 私钥
		plainKey, err := c.rsa.Decrypt(credential.GitSSHPrivateKey)
		if err != nil {
			return errors.New("解密前端传来的 Git SSH 私钥失败: " + err.Error())
		}
		// 2. 再加密存储到数据库
		credential.GitSSHPrivateKey, err = c.rsa.Encrypt(plainKey)
		if err != nil {
			return errors.New("加密 Git SSH 私钥失败: " + err.Error())
		}
	}

	// Docker 凭证
	if credential.DockerPassword != "" {
		// 1. 先解密前端传来的密码
		plainPassword, err := c.rsa.Decrypt(credential.DockerPassword)
		if err != nil {
			return errors.New("解密前端传来的 Docker 密码失败: " + err.Error())
		}
		// 2. 再加密存储到数据库
		credential.DockerPassword, err = c.rsa.Encrypt(plainPassword)
		if err != nil {
			return errors.New("加密 Docker 密码失败: " + err.Error())
		}
	}

	// Kubernetes 凭证
	if credential.K8sToken != "" {
		// 1. 先解密前端传来的 Token
		plainToken, err := c.rsa.Decrypt(credential.K8sToken)
		if err != nil {
			return errors.New("解密前端传来的 K8s Token 失败: " + err.Error())
		}
		// 2. 再加密存储到数据库
		credential.K8sToken, err = c.rsa.Encrypt(plainToken)
		if err != nil {
			return errors.New("加密 K8s Token 失败: " + err.Error())
		}
	}
	if credential.K8sKubeconfig != "" {
		// 1. 先解密前端传来的 Kubeconfig
		plainConfig, err := c.rsa.Decrypt(credential.K8sKubeconfig)
		if err != nil {
			return errors.New("解密前端传来的 K8s Kubeconfig 失败: " + err.Error())
		}
		// 2. 再加密存储到数据库
		credential.K8sKubeconfig, err = c.rsa.Encrypt(plainConfig)
		if err != nil {
			return errors.New("加密 K8s Kubeconfig 失败: " + err.Error())
		}
	}

	credential.UpdatedAt = time.Now().Unix()

	// 使用 Select 只更新指定字段
	return c.db.GetDB().Model(credential).WithContext(ctx).Select(selectFields).Updates(credential).Error
}

// Delete 删除凭证
func (c *CredentialsImpl) Delete(ctx context.Context, credential *model.Credential) error {
	return c.db.GetDB().WithContext(ctx).Delete(credential).Error
}

// Find 查找单个凭证
func (c *CredentialsImpl) Find(ctx context.Context, opts *model.CredentialFindOptions) (*model.Credential, error) {
	var credential model.Credential
	tx := c.db.GetDB().WithContext(ctx)

	if opts.ID > 0 {
		if err := tx.Where("id = ?", opts.ID).First(&credential).Error; err != nil {
			return nil, err
		}
		return &credential, nil
	}

	if opts.Name != "" {
		if err := tx.Where("name = ?", opts.Name).First(&credential).Error; err != nil {
			return nil, err
		}
		return &credential, nil
	}

	if opts.Type != "" {
		if err := tx.Where("type = ?", opts.Type).First(&credential).Error; err != nil {
			return nil, err
		}
		return &credential, nil
	}

	return nil, gorm.ErrRecordNotFound
}

// List 获取凭证列表
func (c *CredentialsImpl) List(ctx context.Context, opts *model.ListOptions) (*model.CredentialSet, error) {
	var (
		credentials []*model.Credential
		total       int64
		tx          = c.db.GetDB().WithContext(ctx).Model(&model.Credential{})
	)

	// 关键字搜索
	if opts.Keyword != "" {
		tx = tx.Where("name LIKE ? OR type LIKE ?",
			"%"+opts.Keyword+"%", "%"+opts.Keyword+"%")
	}

	// 计算总数
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页
	if !opts.All {
		offset := (opts.Page - 1) * opts.PerPage
		tx = tx.Offset(offset).Limit(opts.PerPage)
	}

	// 查询数据
	if err := tx.Order("created_at DESC").Find(&credentials).Error; err != nil {
		return nil, err
	}

	return &model.CredentialSet{
		Total: total,
		Data:  credentials,
	}, nil
}
