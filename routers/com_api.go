package routers

import (
	"context"

	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/config"
	"github.com/kuzane/devops/model"
	"github.com/kuzane/devops/routers/middleware"
	"github.com/kuzane/devops/services"
	"github.com/rs/zerolog/log"
	"github.com/xeipuuv/gojsonschema"
)

type Routers struct {
	// 系统相关
	health     *health
	users      *userRouter
	roles      *roleRouter
	userAuth   *UserRouter
	config     *sysConfig
	rsa        *sysRSA
	permission *permissionRouter
	services   *services.Services
	// 前端相关
	web *webHandler
	// 中间件相关
	middleware *middleware.Middleware
	// 凭证管理相关
	credential     *credentialRouter
	notice         *noticeWebhookRouter
	noticeReceiver *noticeWebhookReceiver
	// CI/CD 流水线相关
	pipeline     *pipelineRouter
	stepApproval *stepApprovalRouter
	stream       *streamRouter
}

func NewRouters(cfg *config.Config, services *services.Services) *Routers {
	cache := newWebhookSchemaCache()

	r := &Routers{
		health:         &health{},
		users:          &userRouter{services: services},
		roles:          &roleRouter{services: services},
		userAuth:       NewUserRouter(services),
		config:         &sysConfig{services: services},
		rsa:            &sysRSA{services: services},
		permission:     &permissionRouter{services: services},
		services:       services,
		middleware:     middleware.NewMiddleware(services.Token, services.RBAC),
		credential:     &credentialRouter{services: services},
		notice:         &noticeWebhookRouter{services: services, cache: cache},
		noticeReceiver: &noticeWebhookReceiver{services: services, cache: cache},
		// CI/CD 流水线相关
		pipeline:     &pipelineRouter{services: services},
		stepApproval: &stepApprovalRouter{services: services},
		stream:       NewStreamRouter(services),
	}

	preloadWebhookSchemas(services, cache)

	return r
}

func (r *Routers) Router(register func(string) *restful.WebService) []*restful.WebService {
	var webServices []*restful.WebService

	{
		// 系统管理相关接口
		sysTags := []string{"系统管理"}
		webServices = append(webServices, r.health.router(register, sysTags)...)
		webServices = append(webServices, r.users.router(register, sysTags)...)
		webServices = append(webServices, r.roles.router(register, sysTags)...)
		webServices = append(webServices, r.userAuth.router(register, sysTags)...)
		webServices = append(webServices, r.config.router(register, sysTags)...)
		webServices = append(webServices, r.rsa.router(register, sysTags)...)
		webServices = append(webServices, r.web.router(register, sysTags)...)
	}

	{
		// 凭证管理相关接口
		credentialTags := []string{"凭证管理"}
		webServices = append(webServices, r.credential.router(register, credentialTags)...)
	}

	{
		// Webhook 配置管理
		noticeTags := []string{"Webhook"}
		webServices = append(webServices, r.notice.router(register, noticeTags)...)
		// Webhook 接收器（独立标签）
		webServices = append(webServices, r.noticeReceiver.router(register, noticeTags)...)
	}

	{
		// CI/CD 流水线相关接口
		pipelineTags := []string{"流水线管理"}
		webServices = append(webServices, r.pipeline.router(register, pipelineTags)...)
		webServices = append(webServices, r.stepApproval.router(register, pipelineTags)...)
		webServices = append(webServices, r.stream.router(register, pipelineTags)...)
	}

	return webServices
}

// StoreRouter 实现 StorageRouter 接口，用于路由自动入库
func (r *Routers) StoreRouter(container *restful.Container) {
	r.permission.StoreRouter(container)
}

// Middleware 实现 RegisterMiddleware 接口，返回中间件列表
func (r *Routers) Middleware() []restful.FilterFunction {
	return r.middleware.Middleware()
}

func preloadWebhookSchemas(services *services.Services, cache *webhookSchemaCache) {
	list, err := services.NoticeWebhooks.List(context.Background(), &model.ListOptions{All: true})
	if err != nil {
		log.Warn().Err(err).Msg("failed to preload webhook schemas")
		return
	}

	for _, item := range list.Items {
		if len(item.Schema) == 0 {
			continue
		}
		schema, err := gojsonschema.NewSchema(gojsonschema.NewBytesLoader(item.Schema))
		if err != nil {
			log.Warn().Err(err).Int64("id", item.ID).Msg("compile webhook schema failed during preload")
			continue
		}
		cache.Set(item.ID, schema)
	}
}
