package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kuzane/devops/internal/cache"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
)

// CredentialCache 凭证缓存服务
type CredentialCache struct {
	credentials Credentials
	rsa         RSAService
	cache       *cache.AutoReloadCache
}

// NewCredentialCache 创建凭证缓存服务
func NewCredentialCache(credentials Credentials, rsa RSAService) *CredentialCache {
	cc := &CredentialCache{
		credentials: credentials,
		rsa:         rsa,
	}

	// 创建自动重载缓存，每5分钟刷新一次
	cc.cache = cache.NewAutoReloadCache(cc.loadCredentials, 5*time.Minute)

	return cc
}

// Start 启动缓存服务
func (c *CredentialCache) Start(ctx context.Context) error {
	if err := c.cache.Start(); err != nil {
		return fmt.Errorf("failed to start credential cache: %w", err)
	}
	log.Info().Msg("Credential cache service started")
	return nil
}

// Stop 停止缓存服务
func (c *CredentialCache) Stop() {
	c.cache.Stop()
	log.Info().Msg("Credential cache service stopped")
}

// loadCredentials 加载所有凭证到缓存
func (c *CredentialCache) loadCredentials(ctx context.Context) error {
	// 查询所有启用的凭证
	credentialSet, err := c.credentials.List(ctx, &model.ListOptions{
		All: true, // 获取所有凭证
	})
	if err != nil {
		return err
	}

	// 清空旧缓存
	c.cache.Clear()

	// 加载新凭证
	for _, cred := range credentialSet.Data {
		if cred.IsActive {
			c.cache.Set(cred.Name, cred)
		}
	}

	log.Info().Int("count", c.cache.Len()).Msg("Credentials loaded into cache")
	return nil
}

// Get 从缓存获取凭证
func (c *CredentialCache) Get(name string) (*model.Credential, bool) {
	value, ok := c.cache.Get(name)
	if !ok {
		return nil, false
	}

	cred, ok := value.(*model.Credential)
	return cred, ok
}

// GetSecrets 根据凭证名称列表获取环境变量
// 返回格式：map[CREDENTIAL_NAME_VARIABLE_NAME]value
// 例如：acr_aliyuncs 凭证会生成：
//   - ACR_ALIYUNCS_DOCKER_REGISTRY
//   - ACR_ALIYUNCS_DOCKER_USERNAME
//   - ACR_ALIYUNCS_DOCKER_PASSWORD
func (c *CredentialCache) GetSecrets(credentialNames []string) map[string]string {
	secrets := make(map[string]string)

	for _, name := range credentialNames {
		cred, ok := c.Get(name)
		if !ok {
			log.Warn().Str("credential", name).Msg("credential not found in cache")
			continue
		}

		// 使用凭证名称作为前缀（转大写，替换特殊字符为下划线）
		prefix := normalizeCredentialName(name)

		switch cred.Type {
		case "git":
			switch cred.GitAuthType {
			case "http":
				secrets[prefix+"_GIT_USERNAME"] = cred.GitUsername
				if cred.GitPassword != "" {
					if decrypted, err := c.rsa.Decrypt(cred.GitPassword); err == nil {
						secrets[prefix+"_GIT_PASSWORD"] = decrypted
					} else {
						log.Error().Err(err).Str("credential", name).Msg("Failed to decrypt Git password")
					}
				}
			case "token":
				if cred.GitUsername != "" {
					secrets[prefix+"_GIT_USERNAME"] = cred.GitUsername
				}
				if cred.GitToken != "" {
					if decrypted, err := c.rsa.Decrypt(cred.GitToken); err == nil {
						secrets[prefix+"_GIT_TOKEN"] = decrypted
						secrets[prefix+"_GIT_PASSWORD"] = decrypted
					} else {
						log.Error().Err(err).Str("credential", name).Msg("Failed to decrypt Git token")
					}
				}
			case "ssh":
				if cred.GitSSHPrivateKey != "" {
					if decrypted, err := c.rsa.Decrypt(cred.GitSSHPrivateKey); err == nil {
						secrets[prefix+"_GIT_SSH_KEY"] = decrypted
					} else {
						log.Error().Err(err).Str("credential", name).Msg("Failed to decrypt Git SSH key")
					}
				}
			}

		case "docker":
			secrets[prefix+"_DOCKER_REGISTRY"] = cred.DockerRegistry
			secrets[prefix+"_DOCKER_USERNAME"] = cred.DockerUsername
			// 解密密码
			if cred.DockerPassword != "" {
				if decrypted, err := c.rsa.Decrypt(cred.DockerPassword); err == nil {
					secrets[prefix+"_DOCKER_PASSWORD"] = decrypted
				} else {
					log.Error().Err(err).Str("credential", name).Msg("Failed to decrypt Docker password")
				}
			}

		case "kubernetes":
			secrets[prefix+"_K8S_SERVER"] = cred.K8sServer
			if cred.K8sAuthType == "token" {
				// 解密 Token
				if cred.K8sToken != "" {
					if decrypted, err := c.rsa.Decrypt(cred.K8sToken); err == nil {
						secrets[prefix+"_K8S_TOKEN"] = decrypted
					} else {
						log.Error().Err(err).Str("credential", name).Msg("Failed to decrypt K8s token")
					}
				}
			} else if cred.K8sAuthType == "kubeconfig" {
				// 解密 Kubeconfig
				if cred.K8sKubeconfig != "" {
					if decrypted, err := c.rsa.Decrypt(cred.K8sKubeconfig); err == nil {
						secrets[prefix+"_K8S_KUBECONFIG"] = decrypted
					} else {
						log.Error().Err(err).Str("credential", name).Msg("Failed to decrypt K8s kubeconfig")
					}
				}
			}
		}
	}

	return secrets
}

// GetSecretsForDisplay 获取用于展示的凭证变量（脱敏）
// 用于在构建详情页面显示使用了哪些凭证变量
func (c *CredentialCache) GetSecretsForDisplay(credentialNames []string) map[string]string {
	secrets := make(map[string]string)

	for _, name := range credentialNames {
		cred, ok := c.Get(name)
		if !ok {
			continue
		}

		prefix := normalizeCredentialName(name)

		switch cred.Type {
		case "git":
			switch cred.GitAuthType {
			case "http":
				secrets[prefix+"_GIT_USERNAME"] = cred.GitUsername
				secrets[prefix+"_GIT_PASSWORD"] = maskSecret(cred.GitPassword)
			case "token":
				if cred.GitUsername != "" {
					secrets[prefix+"_GIT_USERNAME"] = cred.GitUsername
				}
				secrets[prefix+"_GIT_TOKEN"] = maskSecret(cred.GitToken)
				secrets[prefix+"_GIT_PASSWORD"] = maskSecret(cred.GitToken)
			case "ssh":
				secrets[prefix+"_GIT_SSH_KEY"] = maskSecret(cred.GitSSHPrivateKey)
			}

		case "docker":
			secrets[prefix+"_DOCKER_REGISTRY"] = cred.DockerRegistry
			secrets[prefix+"_DOCKER_USERNAME"] = cred.DockerUsername
			secrets[prefix+"_DOCKER_PASSWORD"] = maskSecret(cred.DockerPassword)

		case "kubernetes":
			secrets[prefix+"_K8S_SERVER"] = cred.K8sServer
			if cred.K8sAuthType == "token" {
				secrets[prefix+"_K8S_TOKEN"] = maskSecret(cred.K8sToken)
			} else if cred.K8sAuthType == "kubeconfig" {
				secrets[prefix+"_K8S_KUBECONFIG"] = maskSecret(cred.K8sKubeconfig)
			}
		}
	}

	return secrets
}

// InvalidateCredential 使指定凭证缓存失效
func (c *CredentialCache) InvalidateCredential(name string) {
	c.cache.Delete(name)
	log.Debug().Str("credential", name).Msg("credential cache invalidated")
}

// UpdateCredential 更新缓存中的凭证
func (c *CredentialCache) UpdateCredential(ctx context.Context, name string) error {
	cred, err := c.credentials.Find(ctx, &model.CredentialFindOptions{
		Name: name,
	})
	if err != nil {
		return err
	}

	if cred.IsActive {
		c.cache.Set(name, cred)
	} else {
		c.cache.Delete(name)
	}

	log.Debug().Str("credential", name).Msg("credential cache updated")
	return nil
}

// Reload 手动重新加载所有凭证
func (c *CredentialCache) Reload(ctx context.Context) error {
	return c.loadCredentials(ctx)
}

// normalizeCredentialName 规范化凭证名称为环境变量前缀
// 例如：acr-aliyuncs -> ACR_ALIYUNCS
func normalizeCredentialName(name string) string {
	// 转大写
	name = strings.ToUpper(name)
	// 替换特殊字符为下划线
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ".", "_")
	name = strings.ReplaceAll(name, " ", "_")
	return name
}

// maskSecret 脱敏敏感信息
func maskSecret(secret string) string {
	if len(secret) == 0 {
		return ""
	}
	if len(secret) <= 8 {
		return "******"
	}
	// 显示前4位和后4位，中间用*代替
	return secret[:4] + "******" + secret[len(secret)-4:]
}
