package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	api "github.com/vishenosik/devband-api-gateway/internal/interface/api"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/resolver"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/ws"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type App struct {
	di      *diContainer
	server  *http.Server
	handler *swapHandler
}

func NewApp() *App {
	di := newDIContainer()

	slog.SetDefault(di.Logger())
	slog.Debug("loaded config", slog.Any("config", di.Config()))

	handler := newSwapHandler(api.NewHealthHandler(di.Config(), di.HealthUseCase()))

	return &App{
		di:      di,
		handler: handler,
		server: &http.Server{
			Addr:              di.Config().Server.Addr.String(),
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       60 * time.Second,
			WriteTimeout:      0,
			IdleTimeout:       60 * time.Second,
		},
	}
}

//nolint:gocritic
func (a *App) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ln, err := net.Listen("tcp", a.server.Addr)
	if err != nil {
		slog.Error("listen http", logs.Error(err))
		os.Exit(1)
	}

	go func() {
		slog.Info("starting http server", slog.String("addr", a.server.Addr))
		if err := a.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			slog.Error("http server failed", logs.Error(err))
			os.Exit(1)
		}
	}()

	a.initFullHTTP()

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

	scheduler.Start()

	a.gracefulShutdown(cancel)
}

func (a *App) initFullHTTP() {
	di := a.di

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
		api.WithRestHandler(
			di.HealthUseCase(),
			di.PushUseCase(),
			di.TelegramUseCase(),
			di.MediaUseCase(),
			di.BrandingUseCase(),
		),
		api.WithWebSocketHandler(ws.NewHandler(di.RealtimeHub())),
	)
	if di.Config().Build.Env.IsDev() {
		addr := di.Config().Server.Addr.String()
		if len(addr) > 0 && addr[0] == ':' {
			addr = "localhost" + addr
		}
		slog.Info("GraphQL Playground enabled", slog.String("url", "http://"+addr+"/ui/playground"))
	}

	a.handler.set(gqlServer.Routes())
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

type swapHandler struct {
	mu      sync.RWMutex
	current http.Handler
}

func newSwapHandler(h http.Handler) *swapHandler {
	return &swapHandler{current: h}
}

func (h *swapHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	current := h.current
	h.mu.RUnlock()
	current.ServeHTTP(w, r)
}

func (h *swapHandler) set(next http.Handler) {
	h.mu.Lock()
	h.current = next
	h.mu.Unlock()
}
