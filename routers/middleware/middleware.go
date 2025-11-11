package middleware

import (
	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
)

// Middleware 中间件管理器
type Middleware struct {
	aclMiddleware  *AclMiddleware
	authMiddleware *AuthMiddleware
	logMiddleware  *LogMiddleware
}

// NewMiddleware 创建中间件管理器
func NewMiddleware(tokenService services.TokenService, rbacService services.RBAC) *Middleware {
	return &Middleware{
		aclMiddleware:  NewAclMiddleware(rbacService),
		authMiddleware: NewAuthMiddleware(tokenService, rbacService),
		logMiddleware:  NewLogMiddleware(),
	}
}

// Middleware 返回中间件列表
func (m *Middleware) Middleware() []restful.FilterFunction {
	return []restful.FilterFunction{
		m.corsFilter,
		m.authMiddleware.Filter, // JWT认证中间件，在日志之前以便设置用户信息
		m.logMiddleware.Filter,  // 新的结构化日志中间件
		m.aclMiddleware.Filter,  // RBAC权限中间件
	}
}

// corsFilter CORS中间件
func (m *Middleware) corsFilter(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	// 设置CORS头
	resp.Header().Set("Access-Control-Allow-Origin", "*")
	resp.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
	resp.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Token, X-Username")
	resp.Header().Set("Access-Control-Max-Age", "86400") // 24小时

	// 处理预检请求
	if req.Request.Method == "OPTIONS" {
		resp.WriteHeader(200)
		return
	}

	chain.ProcessFilter(req, resp)
}

// logFilter 日志中间件
func (m *Middleware) logFilter(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	log.Info().Msgf("Request: %s %s", req.Request.Method, req.Request.URL.Path)
	chain.ProcessFilter(req, resp)
}
