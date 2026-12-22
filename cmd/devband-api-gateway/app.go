package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	api "github.com/vishenosik/devband-api-gateway/internal/interface/api"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/resolver"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/ws"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type App struct {
	di     *diContainer
	server *http.Server
}

func NewApp() *App {
	di := newDIContainer()

	slog.SetDefault(di.Logger())
	slog.Debug("loaded config", slog.Any("config", di.Config()))

	gqlResolver := resolver.New(
		di.ServiceUseCase(),
		di.GroupUseCase(),
		di.MonitoringUseCase(),
		di.DutyUseCase(),
		di.WikiUseCase(),
	)
	gqlServer := api.NewServer(
		di.Config(),
		di.TokenVerifier(),
		api.WithGraphQLHandler(gqlResolver),
		api.WithRestHandler(di.PushUseCase(), di.TelegramUseCase(), di.MediaUseCase(), di.BrandingUseCase()),
		api.WithWebSocketHandler(ws.NewHandler(di.RealtimeHub())),
	)
	if di.Config().Build.Env.IsDev() {
		addr := di.Config().Server.Addr.String()
		if len(addr) > 0 && addr[0] == ':' {
			addr = "localhost" + addr
		}
		slog.Info("GraphQL Playground enabled", slog.String("url", "http://"+addr+"/ui/playground"))
	}

	return &App{
		di: di,
		server: &http.Server{
			Addr:              di.Config().Server.Addr.String(),
			Handler:           gqlServer.Routes(),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       60 * time.Second,
			WriteTimeout:      0,
			IdleTimeout:       60 * time.Second,
		},
	}
}

func (a *App) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	evbus := a.di.EventBus()
	scheduler := a.di.Scheduler()

	go a.di.RealtimeHub().Run(ctx, evbus.Sub())

	go a.di.PushUseCase().Run(ctx, evbus.Sub())

	go a.di.AlertingUseCase().Run(ctx, evbus.Sub())

	go a.di.TelegramUseCase().Run(ctx, evbus.Sub())

	go evbus.Run(ctx)

	go func() {
		//nolint:contextcheck
		poller := a.di.Poller()
		if err := poller.Run(ctx); err != nil && ctx.Err() == nil {
			slog.Error("poller stopped", logs.Error(err))
		}
	}()

	slog.Info("starting polling service")

	go func() {
		//nolint:contextcheck
		cleaner := a.di.Cleanup()
		if err := cleaner.Run(ctx); err != nil && ctx.Err() == nil {
			slog.Error("cleanup worker stopped", logs.Error(err))
		}
	}()

	slog.Info("starting check_results cleanup")

	go func() {
		//nolint:contextcheck
		dutyUC := a.di.DutyUseCase()
		if err := dutyUC.Run(ctx); err != nil && ctx.Err() == nil {
			slog.Error("duty reminder worker stopped", logs.Error(err))
		}
	}()

	slog.Info("starting duty reminder scheduler")

	go func() {
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server failed", logs.Error(err))
			os.Exit(1)
		}
	}()

	scheduler.Start()

	a.gracefulShutdown(cancel)
}

func (a *App) gracefulShutdown(cancel context.CancelFunc) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("shutting down")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := a.server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", logs.Error(err))
	}

	if err := a.di.Scheduler().Shutdown(); err != nil {
		slog.Error("shutdown poller scheduler", logs.Error(err))
	}

	a.di.Close()
}
