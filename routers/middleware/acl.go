package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/routers/middleware/session"
	"github.com/kuzane/devops/services"
)

const (
	AclEnable = "acl_enable"
)

// AclMiddleware RBAC权限验证中间件
type AclMiddleware struct {
	rbacService services.RBAC
}

// NewAclMiddleware 创建RBAC中间件
func NewAclMiddleware(rbacService services.RBAC) *AclMiddleware {
	return &AclMiddleware{
		rbacService: rbacService,
	}
}

// Filter RBAC权限过滤器
func (m *AclMiddleware) Filter(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	route := req.SelectedRoute()
	if route != nil {
		if meta := route.Metadata(); len(meta) != 0 {
			if m.extractAcl(meta) {
				// 检查是否同时开启了 Auth
				if !m.extractAuth(meta) {
					m.writeInternalError(resp, fmt.Errorf("开启ACL必须同时开启Auth"))
					return
				}
				// 从请求中获取用户信息
				user := session.GetUserFromContext(req)
				if user == nil {
					m.writeUnauthorized(resp)
					return
				}
				// admin用户放行所有接口
				if strings.ToLower(user.Username) == "admin" {
					chain.ProcessFilter(req, resp)
					return
				}
				// 检查权限
				hasPermission, err := m.rbacService.CheckPermission(req.Request.Context(), user.Username, req.Request.URL.Path, req.Request.Method)
				if err != nil {
					m.writeInternalError(resp, err)
					return
				}
				if !hasPermission {
					m.writeForbidden(resp)
					return
				}
			}
		}
	}

	// 权限验证通过，继续处理请求
	chain.ProcessFilter(req, resp)
}

// writeUnauthorized 写入未授权响应
func (m *AclMiddleware) writeUnauthorized(resp *restful.Response) {
	resp.WriteHeader(http.StatusUnauthorized)
	resp.WriteAsJson(map[string]string{"error": "Unauthorized"})
}

// writeForbidden 写入禁止访问响应
func (m *AclMiddleware) writeForbidden(resp *restful.Response) {
	resp.WriteHeader(http.StatusForbidden)
	resp.WriteAsJson(map[string]string{"error": "Forbidden"})
}

// writeInternalError 写入内部错误响应
func (m *AclMiddleware) writeInternalError(resp *restful.Response, err error) {
	resp.WriteHeader(http.StatusInternalServerError)
	resp.WriteAsJson(map[string]string{"error": "Internal Server Error"})
}

func (m *AclMiddleware) extractAcl(meta map[string]interface{}) bool {
	if s, ok := meta[AclEnable].(bool); ok {
		return s
	}
	return false
}

func (m *AclMiddleware) extractAuth(meta map[string]interface{}) bool {
	if s, ok := meta[AuthEnable].(bool); ok {
		return s
	}
	return false
}
