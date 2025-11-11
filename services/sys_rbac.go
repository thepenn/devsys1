package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/mikespook/gorbac"
	"github.com/rs/zerolog/log"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
)

type RBAC interface {
	InitRBAC(ctx context.Context) error
	CheckPermission(ctx context.Context, username, path, method string) (bool, error)
	ReloadRolePermissions(ctx context.Context, roleName string) error
	ReloadAllPermissions(ctx context.Context) error
	GetUserRole(ctx context.Context, username string) (string, error)
	GetUserPermissions(ctx context.Context, userID int64) ([]string, error)
	PermissionFlag(method, path string) gorbac.Permission
	GetRBAC() *gorbac.RBAC
}

type RBACImpl struct {
	db   *store.DB
	rbac *gorbac.RBAC
	mu   sync.Mutex
}

// NewRBAC 创建RBAC服务
func NewRBAC(db *store.DB) RBAC {
	return &RBACImpl{db: db, rbac: gorbac.New()}
}

type PathMatchPermission struct {
	id string
}

func NewPathMatchPermission(id string) gorbac.Permission {
	return &PathMatchPermission{id: id}
}

func (p *PathMatchPermission) ID() string {
	return p.id
}

func (p *PathMatchPermission) Match(other gorbac.Permission) bool {
	if p.id == other.ID() {
		return true
	}
	// 解析权限标识：method:path
	parts1 := strings.SplitN(p.id, ":", 2)
	parts2 := strings.SplitN(other.ID(), ":", 2)

	if len(parts1) != 2 || len(parts2) != 2 {
		return false
	}

	if parts1[0] != parts2[0] {
		return false
	}
	// 使用KeyMatch3进行路径匹配
	// p.id 是模板路径（如 GET:/api/v1/users/{id}）
	// other.ID() 是请求路径（如 GET:/api/v1/users/1）
	return KeyMatch3(parts2[1], parts1[1])
}

// keyMatch3Re 用于KeyMatch3的正则表达式
var keyMatch3Re = regexp.MustCompile(`\{[^/]+}`)

// KeyMatch3 实现路径匹配算法
func KeyMatch3(key1 string, key2 string) bool {
	// 将通配符 /* 替换为 /.*
	key2 = strings.Replace(key2, "/*", "/.*", -1)
	// 将 {param} 替换为 [^/]+
	key2 = keyMatch3Re.ReplaceAllString(key2, "[^/]+")

	matched, err := regexp.MatchString("^"+key2+"$", key1)
	if err != nil {
		log.Error().Err(err).Msgf("KeyMatch3 regex error: %s", key2)
		return false
	}
	return matched
}

// permissionIdentification 生成权限标识 method:path
func permissionIdentification(method, path string) string {
	return method + ":" + path
}

func (r *RBACImpl) PermissionFlag(method, path string) gorbac.Permission {
	return NewPathMatchPermission(permissionIdentification(method, path))
}

func (r *RBACImpl) GetRBAC() *gorbac.RBAC {
	return r.rbac
}

func (r *RBACImpl) InitRBAC(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rbac = gorbac.New()

	var roles []*model.Role
	err := r.db.GetDB().WithContext(ctx).Preload("Permissions").Find(&roles).Error
	if err != nil {
		return err
	}

	// 第一步：添加所有启用的角色和权限
	for _, role := range roles {
		if role.Status {
			rbacRole := gorbac.NewStdRole(role.Name)

			for _, permission := range role.Permissions {
				permissionFlag := r.PermissionFlag(permission.Method, permission.Path)
				if err := rbacRole.Assign(permissionFlag); err != nil {
					log.Error().Err(err).Msg("role添加权限失败")
					return err
				}
			}

			if err := r.rbac.Add(rbacRole); err != nil {
				log.Error().Err(err).Msg("role添加到RBAC失败")
				return err
			}
		}
	}

	// 第二步：设置角色继承关系
	for _, role := range roles {
		if role.Status && len(role.Parents) > 0 {
			if err := r.rbac.SetParents(role.Name, role.Parents); err != nil {
				log.Error().Err(err).Msg("role权限继承失败")
				return err
			}
		}
	}

	log.Info().Msg("RBAC permissions initialized successfully")
	return nil
}

// CheckPermission 检查用户权限
func (r *RBACImpl) CheckPermission(ctx context.Context, username, path, method string) (bool, error) {
	roleName, err := r.GetUserRole(ctx, username)
	if err != nil {
		return false, err
	}

	if _, _, err := r.rbac.Get(roleName); err != nil {
		log.Warn().Msgf("Role not found in RBAC: %s", roleName)
		return false, nil
	}

	permission := r.PermissionFlag(method, path)
	return r.rbac.IsGranted(roleName, permission, nil), nil
}

// GetUserRole 获取用户角色
func (r *RBACImpl) GetUserRole(ctx context.Context, username string) (string, error) {
	var user model.User
	err := r.db.GetDB().WithContext(ctx).Preload("Roles").Where("username = ?", username).First(&user).Error
	if err != nil {
		return "", err
	}

	// 如果用户有多个角色，返回第一个角色
	if len(user.Roles) > 0 {
		return user.Roles[0].Name, nil
	}

	return "", nil
}

// ReloadRolePermissions 重新加载指定角色的权限
func (r *RBACImpl) ReloadRolePermissions(ctx context.Context, roleName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, _, err := r.rbac.Get(roleName); err == nil {
		_ = r.rbac.Remove(roleName)
	}

	var role model.Role
	err := r.db.GetDB().WithContext(ctx).Preload("Permissions").Where("name = ?", roleName).First(&role).Error
	if err != nil {
		return err
	}

	if role.Status {
		rbacRole := gorbac.NewStdRole(role.Name)

		// 角色授权接口权限
		for _, permission := range role.Permissions {
			permissionFlag := r.PermissionFlag(permission.Method, permission.Path)
			if err := rbacRole.Assign(permissionFlag); err != nil {
				log.Error().Err(err).Msg("role添加权限失败")
				return err
			}
		}

		if err := r.rbac.Add(rbacRole); err != nil {
			log.Error().Err(err).Msg("role添加到RBAC失败")
			return err
		}

		// 设置角色继承关系
		if len(role.Parents) > 0 {
			if err := r.rbac.SetParents(role.Name, role.Parents); err != nil {
				log.Error().Err(err).Msg("role权限继承失败")
				return err
			}
		}
	}

	log.Info().Msgf("Role permissions reloaded: %s", roleName)
	return nil
}

// ReloadAllPermissions 重新加载所有权限
func (r *RBACImpl) ReloadAllPermissions(ctx context.Context) error {
	return r.InitRBAC(ctx)
}

// GetUserPermissions 获取用户权限列表
func (r *RBACImpl) GetUserPermissions(ctx context.Context, userID int64) ([]string, error) {
	// 首先获取用户信息，预加载角色和权限
	var user model.User
	if err := r.db.GetDB().WithContext(ctx).Preload("Roles.Permissions").First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %v", err)
	}

	// admin 用户拥有所有权限
	if user.Username == "admin" {
		return []string{"*"}, nil
	}

	var permissions []string
	// 遍历用户的所有角色
	for _, role := range user.Roles {
		if role.Status {
			// 获取角色的权限（通过 Preload 已经加载）
			for _, perm := range role.Permissions {
				permissions = append(permissions, perm.Identity)
			}
		}
	}

	// 去重
	permissions = r.removeDuplicates(permissions)
	return permissions, nil
}

// removeDuplicates 去除重复元素
func (r *RBACImpl) removeDuplicates(slice []string) []string {
	keys := make(map[string]bool)
	var result []string

	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}

	return result
}
