package config

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Build    BuildInfo
	Server   ServerConfig
	Database DatabaseConfig
	Poller   PollerConfig
	Cleanup  CleanupConfig
	Push     PushConfig
	Notify   NotifyConfig
	Telegram TelegramConfig
	Services ServicesConfig
	Duty     DutyConfig
	S3       S3Config
	Auth     AuthConfig
}

type AddrParam uint16

func (a AddrParam) String() string {
	return fmt.Sprintf(":%d", a)
}

type ServerConfig struct {
	// HTTP server listen address.
	Addr AddrParam `env:"HTTP_ADDR" env-default:"8080"`
}

// AuthConfig configures optional Keycloak OIDC JWT validation.
// When KeycloakURL is empty, authentication is disabled (local/dev without Keycloak).
type AuthConfig struct {
	// KeycloakURL is the Keycloak base URL (issuer base), e.g. http://localhost:8155.
	KeycloakURL string `env:"KEYCLOAK_URL"`
	// KeycloakRealm is the realm name, e.g. devband.
	KeycloakRealm string `env:"KEYCLOAK_REALM" env-default:"devband"`
	// KeycloakClientID is the expected audience / authorized party (public SPA client).
	KeycloakClientID string `env:"KEYCLOAK_CLIENT_ID" env-default:"devband"`
	// KeycloakInsecureSkipVerify is whether to skip certificate verification.
	KeycloakInsecureSkipVerify bool `env:"KEYCLOAK_INSECURE_SKIP_VERIFY" env-default:"false"`
}

// Enabled reports whether JWT authentication is required.
func (c AuthConfig) Enabled() bool {
	return strings.TrimSpace(c.KeycloakURL) != ""
}

// IssuerURL returns the OIDC issuer URL: {KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}.
func (c AuthConfig) IssuerURL() string {
	base := strings.TrimRight(strings.TrimSpace(c.KeycloakURL), "/")
	realm := strings.TrimSpace(c.KeycloakRealm)
	if base == "" || realm == "" {
		return ""
	}
	return base + "/realms/" + realm
}

type DatabaseConfig struct {
	// PostgreSQL connection URL.
	URL string `env:"DATABASE_URL"`
}

type PollerConfig struct {
	// Polling tick interval (Go duration, e.g. 30s, 1m).
	TickInterval time.Duration `env:"POLL_TICK_INTERVAL" env-default:"30s"`
}

type CleanupConfig struct {
	// How often the check_results cleanup worker runs (Go duration, e.g. 1h).
	Interval time.Duration `env:"CLEANUP_INTERVAL" env-default:"1h"`
	// Age after which check_results are deleted (Go duration; 168h = 7 days).
	Retention time.Duration `env:"CLEANUP_RETENTION" env-default:"168h"`
}

type PushConfig struct {
	VAPIDPublicKey  string `env:"VAPID_PUBLIC_KEY"`
	VAPIDPrivateKey string `env:"VAPID_PRIVATE_KEY"`
	VAPIDSubject    string `env:"VAPID_SUBJECT" env-default:"ops@example.com"`
}

// NotifyConfig configures the optional notify-service path for Web Push.
// When GRPCAddr, APIKey, and AMQPURL are all set, subscriptions are dual-written
// to notify over gRPC and delivery is also published to RabbitMQ.
type NotifyConfig struct {
	GRPCAddr     string `env:"NOTIFY_GRPC_ADDR"`
	GRPCInsecure bool   `env:"NOTIFY_GRPC_INSECURE" env-default:"true"`
	APIKey       string `env:"NOTIFY_API_KEY" json:"-"`
	AMQPURL      string `env:"NOTIFY_AMQP_URL" json:"-"`
}

// Enabled reports whether the notify replacement path should be wired.
func (c NotifyConfig) Enabled() bool {
	return strings.TrimSpace(c.GRPCAddr) != "" &&
		strings.TrimSpace(c.APIKey) != "" &&
		strings.TrimSpace(c.AMQPURL) != ""
}

type ServicesConfig struct {
	// Maximum number of non-deleted services.
	MaxCount int `env:"SERVICES_MAX_COUNT" env-default:"50"`
}

type TelegramConfig struct {
	BotToken     string `env:"TELEGRAM_BOT_TOKEN" json:"-"`
	SubscribeKey string `env:"TELEGRAM_SUBSCRIBE_KEY" json:"-"`
}

type DutyConfig struct {
	Timezone string `env:"DUTY_TIMEZONE" env-default:"UTC"`
	NotifyAt string `env:"DUTY_NOTIFY_AT" env-default:"09:00"`
}

type S3Config struct {
	Endpoint     string `env:"S3_ENDPOINT"`
	Region       string `env:"S3_REGION" env-default:"us-east-1"`
	ImagesBucket string `env:"S3_IMAGES_BUCKET"`
	FilesBucket  string `env:"S3_FILES_BUCKET"`
	AccessKey    string `env:"S3_ACCESS_KEY" json:"-"`
	SecretKey    string `env:"S3_SECRET_KEY" json:"-"`
	UsePathStyle bool   `env:"S3_USE_PATH_STYLE" env-default:"true"`
}

func (c S3Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("endpoint", c.Endpoint),
		slog.String("region", c.Region),
		slog.String("images_bucket", c.ImagesBucket),
		slog.String("files_bucket", c.FilesBucket),
		slog.Bool("use_path_style", c.UsePathStyle),
		slog.Bool("access_key_configured", strings.TrimSpace(c.AccessKey) != ""),
		slog.Bool("secret_key_configured", strings.TrimSpace(c.SecretKey) != ""),
	)
}

func (c NotifyConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("enabled", c.Enabled()),
		slog.String("grpc_addr", c.GRPCAddr),
		slog.Bool("grpc_insecure", c.GRPCInsecure),
		slog.Bool("api_key_configured", strings.TrimSpace(c.APIKey) != ""),
		slog.Bool("amqp_url_configured", strings.TrimSpace(c.AMQPURL) != ""),
	)
}

func (c TelegramConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("bot_token_configured", strings.TrimSpace(c.BotToken) != ""),
		slog.Bool("subscribe_key_configured", strings.TrimSpace(c.SubscribeKey) != ""),
	)
}

func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Any("build", c.Build),
		slog.Any("server", c.Server),
		slog.Any("database", c.Database),
		slog.Any("poller", c.Poller),
		slog.Any("cleanup", c.Cleanup),
		slog.Any("push", c.Push),
		slog.Any("notify", c.Notify),
		slog.Any("telegram", c.Telegram),
		slog.Any("services", c.Services),
		slog.Any("duty", c.Duty),
		slog.Any("s3", c.S3),
		slog.Any("auth", c.Auth),
	)
}

func (c AuthConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("enabled", c.Enabled()),
		slog.String("realm", c.KeycloakRealm),
		slog.String("client_id", c.KeycloakClientID),
		slog.String("issuer", c.IssuerURL()),
		slog.Bool("insecure_skip_verify", c.KeycloakInsecureSkipVerify),
	)
}

func Load() (Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			return Config{}, fmt.Errorf("read environment: %w", err)
		}
	}
	cfg.Build = GetBuildInfo()
	return cfg, nil
}
