package main

import (
	"context"

	_ "github.com/joho/godotenv/autoload"
	"github.com/kuzane/devops/config"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"

	"github.com/kuzane/devops/cmd/wire"
	"github.com/kuzane/devops/internal/executor"
	"github.com/kuzane/devops/internal/logger"
	"github.com/kuzane/devops/internal/utils"
)

func main() {
	// 读取配置
	cfg, err := config.Environ()
	if err != nil {
		log.Fatal().Err(err).Msg("get config error")
	}

	// 配置程序ctx
	ctx := utils.WithContext(context.Background())

	// 初始化日志
	if err := logger.InitLogging(cfg.Logging.Level, cfg.Logging.Pretty, true); err != nil {
		log.Fatal().Err(err).Msg("init logger error")
	}

	app, err := wire.WireApp(&cfg)
	if err != nil {
		log.Error().Err(err).Msg("WireApp error")
		return
	}

	if app.BuildCleanup != nil {
		app.BuildCleanup.StartCleanupScheduler(ctx)
	}

	exec := executor.New(
		app.Queue,
		app.DB,
		app.Services.Logs,
		app.Services.CredentialCache,
		app.BuildCleanup,
		executor.Options{
			WorkspaceDir: cfg.Agent.WorkspaceDir,
			BackendType:  cfg.Agent.Backend,
			Capacity:     cfg.Agent.Capacity,
		},
	)
	exec.Start(ctx)

	g := errgroup.Group{}

	// 启动 HTTP Server
	g.Go(func() error {
		log.Info().Str("addr", cfg.Server.Host).Msg("Starting HTTP server")
		return app.HttpServer.ListenAndServe(ctx)
	})

	if err := g.Wait(); err != nil {
		log.Error().Err(err).Msg("Server stop error")
	}
}
