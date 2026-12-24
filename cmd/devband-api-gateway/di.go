package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	alertinguc "github.com/vishenosik/devband-api-gateway/internal/app/services/alerting"
	brandinguc "github.com/vishenosik/devband-api-gateway/internal/app/services/branding"
	cleanupuc "github.com/vishenosik/devband-api-gateway/internal/app/services/cleanup"
	dashboarduc "github.com/vishenosik/devband-api-gateway/internal/app/services/dashboard"
	dutyuc "github.com/vishenosik/devband-api-gateway/internal/app/services/duty"
	mediauc "github.com/vishenosik/devband-api-gateway/internal/app/services/media"
	monitoringuc "github.com/vishenosik/devband-api-gateway/internal/app/services/monitoring"
	"github.com/vishenosik/devband-api-gateway/internal/app/services/poller"
	pushuc "github.com/vishenosik/devband-api-gateway/internal/app/services/push"
	"github.com/vishenosik/devband-api-gateway/internal/app/services/service"
	telegramuc "github.com/vishenosik/devband-api-gateway/internal/app/services/telegram"
	wikiuc "github.com/vishenosik/devband-api-gateway/internal/app/services/wiki"
	"github.com/vishenosik/devband-api-gateway/internal/app/wrappers/notifier"
	"github.com/vishenosik/devband-api-gateway/internal/app/wrappers/notifypush"
	"github.com/vishenosik/devband-api-gateway/internal/app/wrappers/publisher"
	"github.com/vishenosik/devband-api-gateway/internal/app/wrappers/retryer"
	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
	httpprobe "github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/http"
	notifyint "github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/notify"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/oidc"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/realtime"
	s3store "github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/s3"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/webpush"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/ws"
	"github.com/vishenosik/devband-api-gateway/pkg/eventbus"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const maxConcurrentJobs uint = 8

type diContainer struct {
	cfg           *config.Config
	logger        *slog.Logger
	pool          *pgxpool.Pool
	queries       *db.Queries
	scheduler     gocron.Scheduler
	tokenVerifier repositories.TokenVerifier

	// repositories

	serviceRepo          repositories.ServiceRepository
	groupRepo            repositories.GroupRepository
	hostRepo             repositories.HostRepository
	endpointRepo         repositories.EndpointRepository
	serviceStateRepo     repositories.ServiceStateRepository
	checkResultRepo      repositories.CheckResultRepository
	pushSubscriptionRepo repositories.PushSubscriptionRepository
	alertStateRepo       repositories.AlertStateRepository
	telegramChatRepo     repositories.TelegramChatRepository
	telegramTemplateRepo repositories.TelegramTemplateRepository
	dutyMemberRepo       repositories.DutyMemberRepository
	dutyEntryRepo        repositories.DutyEntryRepository
	dutyHolidayRepo      repositories.DutyHolidayRepository
	wikiSectionRepo      repositories.WikiSectionRepository
	wikiDocumentRepo     repositories.WikiDocumentRepository
	settingsRepo         repositories.SettingsRepository
	imagesStore          repositories.ObjectStore
	filesStore           repositories.ObjectStore
	objectStoresReady    bool

	// services

	eventBus    *eventbus.EventBus
	realtimeHub *realtime.Hub

	prober            repositories.Prober
	pushNotifier      repositories.PushNotifier
	notifyClient      repositories.NotifyClient
	txManager         repositories.TxManager
	serviceUseCase    interfaces.ServiceUseCase
	groupUseCase      interfaces.GroupUseCase
	hostUseCase       interfaces.HostUseCase
	endpointUseCase   interfaces.EndpointUseCase
	monitoringUseCase interfaces.MonitoringQueryUseCase
	dashboardUseCase  interfaces.DashboardQueryUseCase
	pushUseCase       interfaces.PushUseCase
	alertingUseCase   interfaces.AlertingUseCase
	telegramUseCase   interfaces.TelegramUseCase
	dutyUseCase       interfaces.DutyUseCase
	wikiUseCase       interfaces.WikiUseCase
	mediaUseCase      interfaces.MediaUseCase
	brandingUseCase   interfaces.BrandingUseCase
	poller            interfaces.Poller
	cleanup           interfaces.Cleanup
}

func newDIContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) Config() *config.Config {
	if d.cfg == nil {
		cfg, err := config.Load()
		if err != nil {
			slog.Error("failed to load config", logs.Error(err))
			os.Exit(1)
		}
		d.cfg = &cfg
	}
	return d.cfg
}

func (d *diContainer) Logger() *slog.Logger {
	if d.logger == nil {
		cfg := d.Config()

		logger := logs.NewLogger(logs.LoggerConfig{
			AppName:     cfg.Build.ServiceName,
			Env:         cfg.Build.Env,
			EnableDebug: config.FlagDebug,
		})

		d.logger = logger
	}
	return d.logger
}

func (d *diContainer) Pool() *pgxpool.Pool {
	if d.pool == nil {
		pool, err := postgres.NewPool(context.Background(), d.Config().Database.URL)
		if err != nil {
			slog.Error("failed to connect to database", logs.Error(err))
			os.Exit(1)
		}
		d.pool = pool
	}
	return d.pool
}

func (d *diContainer) Queries() *db.Queries {
	if d.queries == nil {
		d.queries = db.New(d.Pool())
	}
	return d.queries
}

func (d *diContainer) Scheduler() gocron.Scheduler {
	if d.scheduler == nil {
		scheduler, err := gocron.NewScheduler(
			gocron.WithLocation(time.UTC),
			gocron.WithLimitConcurrentJobs(maxConcurrentJobs, gocron.LimitModeWait),
		)
		if err != nil {
			slog.Error("create poller scheduler", logs.Error(err))
			os.Exit(1)
		}
		d.scheduler = scheduler
	}
	return d.scheduler
}

func (d *diContainer) ServiceRepo() repositories.ServiceRepository {
	if d.serviceRepo == nil {
		d.serviceRepo = postgres.NewServiceRepository(d.Queries())
	}
	return d.serviceRepo
}

func (d *diContainer) GroupRepo() repositories.GroupRepository {
	if d.groupRepo == nil {
		d.groupRepo = postgres.NewGroupRepository(d.Queries())
	}
	return d.groupRepo
}

func (d *diContainer) HostRepo() repositories.HostRepository {
	if d.hostRepo == nil {
		d.hostRepo = postgres.NewHostRepository(d.Queries())
	}
	return d.hostRepo
}

func (d *diContainer) EndpointRepo() repositories.EndpointRepository {
	if d.endpointRepo == nil {
		d.endpointRepo = postgres.NewEndpointRepository(d.Queries())
	}
	return d.endpointRepo
}

func (d *diContainer) ServiceStateRepo() repositories.ServiceStateRepository {
	if d.serviceStateRepo == nil {
		d.serviceStateRepo = postgres.NewServiceStateRepository(d.Queries())
	}
	return d.serviceStateRepo
}

func (d *diContainer) CheckResultRepo() repositories.CheckResultRepository {
	if d.checkResultRepo == nil {
		d.checkResultRepo = postgres.NewCheckResultRepository(d.Queries())
	}
	return d.checkResultRepo
}

func (d *diContainer) PushSubscriptionRepo() repositories.PushSubscriptionRepository {
	if d.pushSubscriptionRepo == nil {
		d.pushSubscriptionRepo = postgres.NewPushSubscriptionRepository(d.Queries())
	}
	return d.pushSubscriptionRepo
}

func (d *diContainer) Prober() repositories.Prober {
	if d.prober == nil {
		d.prober = retryer.NewProberRetry(httpprobe.NewProber())
	}
	return d.prober
}

func (d *diContainer) NotifyClient() repositories.NotifyClient {
	if d.notifyClient == nil {
		cfg := d.Config().Notify
		if !cfg.Enabled() {
			d.notifyClient = notifyint.Noop()
			return d.notifyClient
		}

		client, err := notifyint.New(context.Background(), cfg, d.Logger())
		if err != nil {
			slog.Error("notify client unavailable; keeping in-process web push", logs.Error(err))
			d.notifyClient = notifyint.Noop()
			return d.notifyClient
		}
		d.notifyClient = client
		slog.Info("notify client enabled",
			slog.String("grpc_addr", cfg.GRPCAddr),
			slog.Bool("grpc_insecure", cfg.GRPCInsecure),
		)
	}
	return d.notifyClient
}

func (d *diContainer) PushNotifier() repositories.PushNotifier {
	if d.pushNotifier == nil {
		d.pushNotifier = notifier.Fanout(
			webpush.NewSender(
				d.PushSubscriptionRepo(),
				d.Config().Push,
			),
			notifyint.NewSender(
				d.PushSubscriptionRepo(),
				d.NotifyClient(),
			),
		)
	}
	return d.pushNotifier
}

func (d *diContainer) RealtimeHub() *realtime.Hub {
	if d.realtimeHub == nil {
		d.realtimeHub = realtime.NewHub(
			ws.NewSnapshotEncoder(d.DashboardUseCase()),
			ws.NewServiceEncoder(d.DashboardUseCase()),
			realtime.WikiEncoder(ws.NewWikiEncoder(d.WikiUseCase())),
		)
	}
	return d.realtimeHub
}

func (d *diContainer) TxManager() repositories.TxManager {
	if d.txManager == nil {
		d.txManager = postgres.NewTxManager(d.Pool())
	}
	return d.txManager
}

func (d *diContainer) ServiceUseCase() interfaces.ServiceUseCase {
	if d.serviceUseCase == nil {
		d.serviceUseCase = publisher.NewServiceUseCase(
			service.NewServiceUseCase(
				d.ServiceRepo(),
				d.GroupRepo(),
				d.HostUseCase(),
				d.EndpointUseCase(),
				d.TxManager(),
				d.Config().Services.MaxCount,
			),
			d.EventBus(),
		)
	}
	return d.serviceUseCase
}

func (d *diContainer) GroupUseCase() interfaces.GroupUseCase {
	if d.groupUseCase == nil {
		d.groupUseCase = service.NewGroupUseCase(
			d.GroupRepo(),
			d.ServiceRepo(),
			d.TxManager(),
		)
	}
	return d.groupUseCase
}

func (d *diContainer) HostUseCase() interfaces.HostUseCase {
	if d.hostUseCase == nil {
		d.hostUseCase = service.NewHostUseCase(d.HostRepo(), d.ServiceRepo())
	}
	return d.hostUseCase
}

func (d *diContainer) EndpointUseCase() interfaces.EndpointUseCase {
	if d.endpointUseCase == nil {
		d.endpointUseCase = service.NewEndpointUseCase(d.EndpointRepo(), d.ServiceRepo())
	}
	return d.endpointUseCase
}

func (d *diContainer) MonitoringUseCase() interfaces.MonitoringQueryUseCase {
	if d.monitoringUseCase == nil {
		d.monitoringUseCase = monitoringuc.NewUseCase(d.ServiceStateRepo(), d.CheckResultRepo())
	}
	return d.monitoringUseCase
}

func (d *diContainer) DashboardUseCase() interfaces.DashboardQueryUseCase {
	if d.dashboardUseCase == nil {
		d.dashboardUseCase = dashboarduc.NewUseCase(
			d.ServiceUseCase(),
			d.HostUseCase(),
			d.EndpointUseCase(),
			d.MonitoringUseCase(),
		)
	}
	return d.dashboardUseCase
}

func (d *diContainer) PushUseCase() interfaces.PushUseCase {
	if d.pushUseCase == nil {
		d.pushUseCase = notifypush.Wrap(
			pushuc.NewService(
				d.PushSubscriptionRepo(),
				d.PushNotifier(),
				d.Config().Push.VAPIDPublicKey,
			),
			d.PushSubscriptionRepo(),
			d.NotifyClient(),
		)
	}
	return d.pushUseCase
}

func (d *diContainer) TelegramChatRepo() repositories.TelegramChatRepository {
	if d.telegramChatRepo == nil {
		d.telegramChatRepo = postgres.NewTelegramChatRepository(d.Queries())
	}
	return d.telegramChatRepo
}

func (d *diContainer) TelegramTemplateRepo() repositories.TelegramTemplateRepository {
	if d.telegramTemplateRepo == nil {
		d.telegramTemplateRepo = postgres.NewTelegramTemplateRepository(d.Queries())
	}
	return d.telegramTemplateRepo
}

func (d *diContainer) TelegramUseCase() interfaces.TelegramUseCase {
	if d.telegramUseCase == nil {
		uc, err := telegramuc.New(
			d.TelegramChatRepo(),
			d.TelegramTemplateRepo(),
			telegramuc.Config{
				BotToken:     d.Config().Telegram.BotToken,
				SubscribeKey: d.Config().Telegram.SubscribeKey,
			},
			d.Logger(),
			d.DutyUseCase(),
		)
		if err != nil {
			slog.Error("failed to create telegram service", logs.Error(err))
			os.Exit(1)
		}
		d.telegramUseCase = uc
	}
	return d.telegramUseCase
}

func (d *diContainer) DutyMemberRepo() repositories.DutyMemberRepository {
	if d.dutyMemberRepo == nil {
		d.dutyMemberRepo = postgres.NewDutyMemberRepository(d.Queries())
	}
	return d.dutyMemberRepo
}

func (d *diContainer) DutyEntryRepo() repositories.DutyEntryRepository {
	if d.dutyEntryRepo == nil {
		d.dutyEntryRepo = postgres.NewDutyEntryRepository(d.Queries())
	}
	return d.dutyEntryRepo
}

func (d *diContainer) DutyHolidayRepo() repositories.DutyHolidayRepository {
	if d.dutyHolidayRepo == nil {
		d.dutyHolidayRepo = postgres.NewDutyHolidayRepository(d.Queries())
	}
	return d.dutyHolidayRepo
}

func (d *diContainer) WikiSectionRepo() repositories.WikiSectionRepository {
	if d.wikiSectionRepo == nil {
		d.wikiSectionRepo = postgres.NewWikiSectionRepository(d.Queries())
	}
	return d.wikiSectionRepo
}

func (d *diContainer) WikiDocumentRepo() repositories.WikiDocumentRepository {
	if d.wikiDocumentRepo == nil {
		d.wikiDocumentRepo = postgres.NewWikiDocumentRepository(d.Queries())
	}
	return d.wikiDocumentRepo
}

func (d *diContainer) initObjectStores() {
	if d.objectStoresReady {
		return
	}
	cfg := d.Config().S3
	images, err := s3store.New(context.Background(), cfg, cfg.ImagesBucket)
	if err != nil {
		slog.Error("images object store unavailable", logs.Error(err))
	}
	files, err := s3store.New(context.Background(), cfg, cfg.FilesBucket)
	if err != nil {
		slog.Error("files object store unavailable", logs.Error(err))
	}
	d.imagesStore = images
	d.filesStore = files
	d.objectStoresReady = true
}

func (d *diContainer) MediaUseCase() interfaces.MediaUseCase {
	if d.mediaUseCase == nil {
		d.initObjectStores()
		d.mediaUseCase = mediauc.New(d.imagesStore, d.filesStore)
	}
	return d.mediaUseCase
}

func (d *diContainer) SettingsRepo() repositories.SettingsRepository {
	if d.settingsRepo == nil {
		d.settingsRepo = postgres.NewSettingsRepository(d.Queries())
	}
	return d.settingsRepo
}

func (d *diContainer) BrandingUseCase() interfaces.BrandingUseCase {
	if d.brandingUseCase == nil {
		d.brandingUseCase = brandinguc.New(d.SettingsRepo())
	}
	return d.brandingUseCase
}

func (d *diContainer) WikiUseCase() interfaces.WikiUseCase {
	if d.wikiUseCase == nil {
		d.wikiUseCase = publisher.NewWikiUseCase(
			wikiuc.New(
				d.WikiSectionRepo(),
				d.WikiDocumentRepo(),
				d.TxManager(),
			),
			d.EventBus(),
		)
	}
	return d.wikiUseCase
}

func (d *diContainer) DutyUseCase() interfaces.DutyUseCase {
	if d.dutyUseCase == nil {
		cfg := d.Config().Duty
		loc, err := time.LoadLocation(cfg.Timezone)
		if err != nil {
			slog.Error("invalid duty timezone", slog.String("timezone", cfg.Timezone), logs.Error(err))
			os.Exit(1)
		}
		if _, err := time.Parse("15:04", cfg.NotifyAt); err != nil {
			slog.Error("invalid duty notify time", slog.String("notify_at", cfg.NotifyAt), logs.Error(err))
			os.Exit(1)
		}
		d.dutyUseCase = dutyuc.New(
			d.DutyMemberRepo(),
			d.DutyEntryRepo(),
			d.DutyHolidayRepo(),
			d.TxManager(),
			d.EventBus(),
			d.Scheduler(),
			dutyuc.Config{
				Timezone: loc,
				NotifyAt: cfg.NotifyAt,
			},
		)
	}
	return d.dutyUseCase
}

func (d *diContainer) AlertStateRepo() repositories.AlertStateRepository {
	if d.alertStateRepo == nil {
		d.alertStateRepo = postgres.NewAlertStateRepository(d.Queries())
	}
	return d.alertStateRepo
}

func (d *diContainer) AlertingUseCase() interfaces.AlertingUseCase {
	if d.alertingUseCase == nil {
		d.alertingUseCase = alertinguc.New(
			d.ServiceRepo(),
			d.ServiceStateRepo(),
			d.AlertStateRepo(),
			d.CheckResultRepo(),
			d.EventBus(),
		)
	}
	return d.alertingUseCase
}

func (d *diContainer) Poller() interfaces.Poller {
	if d.poller == nil {
		d.poller = poller.New(
			d.ServiceRepo(),
			d.HostRepo(),
			d.EndpointRepo(),
			d.ServiceStateRepo(),
			d.CheckResultRepo(),
			d.Prober(),
			d.EventBus(),
			d.Config().Poller.TickInterval,
			d.Scheduler(),
		)
	}
	return d.poller
}

func (d *diContainer) Cleanup() interfaces.Cleanup {
	if d.cleanup == nil {
		cfg := d.Config().Cleanup
		d.cleanup = cleanupuc.New(
			d.CheckResultRepo(),
			cfg.Interval,
			cfg.Retention,
			d.Scheduler(),
		)
	}
	return d.cleanup
}

func (d *diContainer) Close() {
	if d.notifyClient != nil {
		if err := d.notifyClient.Close(); err != nil {
			slog.Error("close notify client", logs.Error(err))
		}
	}
	if d.pool != nil {
		d.pool.Close()
		d.eventBus.Close()
	}
}

func (d *diContainer) EventBus() *eventbus.EventBus {
	if d.eventBus == nil {
		d.eventBus = eventbus.NewEventBus()
	}
	return d.eventBus
}

// TokenVerifier returns the OIDC JWT verifier for the configured identity provider.
// Empty provider config (for keycloak: empty KEYCLOAK_URL) leaves auth off (nil verifier).
func (d *diContainer) TokenVerifier() repositories.TokenVerifier {
	if d.tokenVerifier == nil {
		cfg := d.Config().Auth
		verifier, err := oidc.NewVerifier(context.Background(), cfg)
		if err != nil {
			slog.Error("failed to init OIDC verifier", logs.Error(err),
				slog.String("provider", cfg.ProviderName()),
				slog.String("issuer", cfg.IssuerURL()),
			)
			os.Exit(1)
		}
		if verifier == nil {
			slog.Info("OIDC auth disabled")
			return nil
		}
		d.tokenVerifier = verifier
		slog.Info("OIDC auth enabled",
			slog.String("provider", cfg.ProviderName()),
			slog.String("issuer", cfg.IssuerURL()),
			slog.String("client_id", cfg.Keycloak.ClientID),
		)
	}

	return d.tokenVerifier
}
