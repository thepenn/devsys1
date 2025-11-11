package middleware

import (
	"github.com/emicklei/go-restful/v3"
)

type LogMiddleware struct {
	enabled bool
}

// NewLogMiddleware 创建日志中间件
func NewLogMiddleware() *LogMiddleware {
	return &LogMiddleware{
		enabled: true,
	}
}
func (m *LogMiddleware) Filter(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	chain.ProcessFilter(req, resp)
}
