//go:build wireinject
// +build wireinject

package wire

import (
	"context"
	"fmt"

	"github.com/google/wire"
	"github.com/kuzane/devops/config"
	"github.com/kuzane/devops/internal/handler"
	"github.com/kuzane/devops/internal/queue"
	"github.com/kuzane/devops/internal/server"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/routers"
	"github.com/kuzane/devops/services"
)

// App 结构体定义
type App struct {
	HttpServer   *server.HttpServer
	BuildCleanup *services.BuildCleanupService
	Services     *services.Services
	Queue        queue.Queue
	DB           *store.DB
}

// NewApp 创建应用实例
func NewApp(httpServer *server.HttpServer, buildCleanup *services.BuildCleanupService, services *services.Services, q queue.Queue, db *store.DB) *App {
	return &App{
		HttpServer:   httpServer,
		BuildCleanup: buildCleanup,
		Services:     services,
		Queue:        q,
		DB:           db,
	}
}

func WireApp(cfg *config.Config) (*App, error) {
	wire.Build(
		providerSet,
		NewApp,
	)
	return nil, nil
}

var providerSet = wire.NewSet(
	InjectedDB,
	InjectedQueue,
	InjectedServices,
	InjectedHandler,
	InjectedHttpServer,
	InjectedRouters,
	// 服务提供者
	services.NewConfigs,
	services.NewUsers,
	services.NewRBAC,
	services.NewRsaService,
	services.NewTokenService,
	services.NewAuthService,
	services.NewUserService,
	services.NewRoles,
	services.NewPermissions,
	services.NewPipelines,
	// CI/CD 流水线服务提供者
	services.NewWorkflows,
	services.NewSteps,
	services.NewApprovalService,
	services.NewCredentials,
	services.NewCredentialCache,
	services.NewLogs,
	services.NewBuildCleanupService,
	services.NewNoticeWebhooks,
)

func InjectedDB(cfg *config.Config) (*store.DB, error) {
	return store.Connect(cfg.Database.Datasource, cfg.Database.MaxConnections, cfg.Database.ShowSql)
}

func InjectedQueue(cfg *config.Config) (queue.Queue, error) {
	// 创建内存队列（后续可以根据配置选择 Redis Queue）
	// 使用 background context，因为 queue 的生命周期与应用一致
	return queue.New(context.Background(), queue.Config{})
}

// Hub 已移除，改用 SSE 进行日志流式传输

func InjectedServices(
	configs services.Configs,
	users services.Users,
	user services.User,
	roles services.Roles,
	permissions services.Permissions,
	rbac services.RBAC,
	rsa services.RSAService,
	auth services.Auth,
	token services.TokenService,
	pipelines services.Pipelines,
	// CI/CD 流水线服务
	workflows services.Workflows,
	steps services.Steps,
	stepApproval services.ApprovalService,
	credentials services.Credentials,
	credentialCache *services.CredentialCache,
	logs services.Logs,
	noticeWebhooks services.NoticeWebhooks,
	q queue.Queue,
) *services.Services {
	svcs := &services.Services{
		Users:       users,
		User:        user,
		Roles:       roles,
		Configs:     configs,
		Permissions: permissions,
		RBAC:        rbac,
		RSA:         rsa,
		Auth:        auth,
		Token:       token,
		Pipelines:   pipelines,
		// CI/CD 流水线服务
		Workflows:       workflows,
		Steps:           steps,
		StepApproval:    stepApproval,
		Credentials:     credentials,
		CredentialCache: credentialCache,
		Logs:            logs,
		Queue:           q,
		NoticeWebhooks:  noticeWebhooks,
	}

	if err := svcs.Init(context.Background()); err != nil {
		panic(fmt.Sprintf("Failed to initialize services: %v", err))
	}

	// 启动凭证缓存
	if err := credentialCache.Start(context.Background()); err != nil {
		panic(fmt.Sprintf("Failed to start credential cache: %v", err))
	}

	return svcs
}

func InjectedRouters(cfg *config.Config, services *services.Services) *routers.Routers {
	return routers.NewRouters(cfg, services)
}

func InjectedHandler(cfg *config.Config, routers *routers.Routers) *handler.Handler {
	return handler.NewHandler(
		handler.WithConfig(cfg),
		handler.WithRegisterControllers(routers),
		handler.WithRegisterMiddlewares(routers),
		handler.WithStorageRouter(routers),
	)
}

func InjectedHttpServer(cfg *config.Config, h *handler.Handler) *server.HttpServer {
	return server.NewHttpServer(cfg.Server.Host, h.Handler())
}
