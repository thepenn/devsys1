package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/routers/middleware/session"
	"github.com/kuzane/devops/services"
)

// AuthEnable 认证启用元数据键
const AuthEnable = "auth_enable"

// AuthMiddleware JWT认证中间件
type AuthMiddleware struct {
	tokenService services.TokenService
	rbacService  services.RBAC
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(tokenService services.TokenService, rbacService services.RBAC) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: tokenService,
		rbacService:  rbacService,
	}
}

// Filter 认证过滤器
func (m *AuthMiddleware) Filter(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	route := req.SelectedRoute()
	if route != nil {
		if meta := route.Metadata(); len(meta) != 0 {
			if m.extractAuth(meta) {
				// 获取 Authorization 头
				authHeader := req.HeaderParameter("Authorization")
				if authHeader == "" {
					m.unauthorized(resp, "缺少认证令牌")
					return
				}
				tokenString, err := m.extractToken(authHeader)
				if err != nil {
					m.unauthorized(resp, "无效的认证格式")
					return
				}
				// 验证令牌并获取用户信息
				user, err := m.authenticateUser(req.Request.Context(), tokenString)
				if err != nil {
					m.unauthorized(resp, fmt.Sprintf("认证失败: %v", err))
					return
				}
				// 将用户信息保存到上下文
				m.setUserToContext(req, user)
			}
		}
	}
	chain.ProcessFilter(req, resp)
}

func (m *AuthMiddleware) unauthorized(resp *restful.Response, message string) {
	resp.WriteHeader(http.StatusUnauthorized)
	_ = resp.WriteAsJson(map[string]interface{}{
		"error":   "Unauthorized",
		"message": message,
		"code":    401,
	})
}

func (m *AuthMiddleware) extractAuth(meta map[string]interface{}) bool {
	if s, ok := meta[AuthEnable].(bool); ok {
		return s
	}
	return false
}

// extractToken 从 Authorization 头中提取 token
func (m *AuthMiddleware) extractToken(authHeader string) (string, error) {
	// 检查 Bearer 格式
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", fmt.Errorf("无效的认证格式")
	}
	return parts[1], nil
}

// authenticateUser 认证用户
func (m *AuthMiddleware) authenticateUser(ctx context.Context, tokenString string) (*model.User, error) {
	// 验证本地 JWT token
	user, err := m.tokenService.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, fmt.Errorf("令牌验证失败: %v", err)
	}
	return user, nil
}

// setUserToContext 将用户信息设置到上下文
func (m *AuthMiddleware) setUserToContext(req *restful.Request, user *model.User) {
	// 设置用户基本信息
	session.SetUserToContext(req, user)
	session.SetUsernameToContext(req, user.Username)
	session.SetUserIDKeyToContext(req, user.ID)
}
