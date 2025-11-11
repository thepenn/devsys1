package routers

import (
	"context"
	"strings"

	restfulOpenapi "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
)

const (
	RouteStorage  = "route.storage" // 路由存储标识
	RouteKindName = "route.kind"    // 系统类别名称
)

type permissionRouter struct {
	services *services.Services
}

func (p *permissionRouter) StoreRouter(container *restful.Container) {
	var endpoints = make([]*model.Permission, 0)

	for _, ws := range container.RegisteredWebServices() {
		for _, route := range ws.Routes() {
			if identity := p.extractIdentity(route.Metadata); identity != "" {
				permission := &model.Permission{
					Path:        p.normalizeURL(route.Path),
					Method:      route.Method,
					Module:      p.extractModule(route.Metadata),
					Kind:        p.extractKind(route.Metadata),
					Identity:    identity,
					Description: route.Doc,
				}
				endpoints = append(endpoints, permission)
			}
		}
	}

	p.set(endpoints)
}

func (p *permissionRouter) normalizeURL(url string) string {
	if url != "/" && strings.HasSuffix(url, "/") {
		return strings.TrimSuffix(url, "/")
	}
	return url
}

func (p *permissionRouter) extractModule(metadata map[string]interface{}) string {
	if tags, ok := metadata[restfulOpenapi.KeyOpenAPITags].([]string); ok && len(tags) > 0 {
		return tags[0]
	}
	return "default"
}

func (p *permissionRouter) extractKind(metadata map[string]interface{}) string {
	if kind, ok := metadata[RouteKindName].(string); ok {
		return kind
	}
	return "default"
}

func (p *permissionRouter) extractIdentity(metadata map[string]interface{}) string {
	if identity, ok := metadata[RouteStorage].(string); ok {
		return identity
	}
	return ""
}

func (p *permissionRouter) set(endpoints []*model.Permission) {
	for _, e := range endpoints {
		if err := p.services.Permissions.Set(context.Background(), e); err != nil {
			log.Error().Err(err).Msgf("%s路由入库失败", e.Identity)
			if strings.Contains(err.Error(), "doesn't exist") {
				log.Warn().Msg("数据库表尚未创建，跳过路由入库")
				continue
			}
			continue
		}
	}
}
