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

const (
	AuthProviderKeycloak    = "keycloak"
	AuthProviderZitadel     = "zitadel"
	AuthProviderDisabled    = "disabled"
	DefaultKeycloakRealm    = "devband"
	DefaultKeycloakClientID = "devband"
	DefaultZitadelClientID  = "devband"
)

// AuthConfig selects an identity-provider module for optional OIDC JWT validation.
// AUTH_PROVIDER=disabled turns JWT auth off. For keycloak, empty KEYCLOAK_URL also disables auth.
type AuthConfig struct {
	// Provider is the identity-provider module (keycloak, zitadel, disabled).
	Provider string `env:"AUTH_PROVIDER" env-default:"keycloak"`
	Keycloak KeycloakAuthConfig
	Zitadel  ZitadelAuthConfig
}

// ZitadelAuthConfig is the Zitadel identity-provider settings.
type ZitadelAuthConfig struct {
	// URL is the Zitadel instance URL (OIDC issuer), e.g. https://my-instance.zitadel.cloud.
	URL string `env:"ZITADEL_URL"`
	// OrgID is optional; when set it is exposed to the SPA as realm for org-scoped OIDC scopes.
	OrgID string `env:"ZITADEL_ORG_ID"`
	// ClientID is the public User Agent application id (aud / azp).
	ClientID string `env:"ZITADEL_CLIENT_ID" env-default:"devband"`
	// InsecureSkipVerify skips TLS certificate verification for JWKS discovery.
	InsecureSkipVerify bool `env:"ZITADEL_INSECURE_SKIP_VERIFY" env-default:"false"`
}

// KeycloakAuthConfig is the Keycloak identity-provider settings.
// KEYCLOAK_* names are kept so existing .env files keep working.
type KeycloakAuthConfig struct {
	// URL is the Keycloak base URL (issuer base), e.g. http://localhost:8155.
	URL string `env:"KEYCLOAK_URL"`
	// Realm is the realm name, e.g. devband.
	Realm string `env:"KEYCLOAK_REALM" env-default:"devband"`
	// ClientID is the expected audience / authorized party (public SPA client).
	ClientID string `env:"KEYCLOAK_CLIENT_ID" env-default:"devband"`
	// InsecureSkipVerify skips TLS certificate verification.
	InsecureSkipVerify bool `env:"KEYCLOAK_INSECURE_SKIP_VERIFY" env-default:"false"`
}

// ProviderName returns the normalized identity-provider id (default keycloak).
func (c AuthConfig) ProviderName() string {
	provider := strings.ToLower(strings.TrimSpace(c.Provider))
	if provider == "" {
		return AuthProviderKeycloak
	}
	return provider
}

// Validate reports unknown AUTH_PROVIDER values.
func (c AuthConfig) Validate() error {
	switch c.ProviderName() {
	case AuthProviderKeycloak, AuthProviderZitadel, AuthProviderDisabled:
		return nil
	default:
		return fmt.Errorf("unknown auth provider %q", strings.TrimSpace(c.Provider))
	}
}

// Enabled reports whether the selected provider is configured.
// disabled is always off. keycloak needs KEYCLOAK_URL; zitadel needs ZITADEL_URL.
func (c AuthConfig) Enabled() bool {
	switch c.ProviderName() {
	case AuthProviderDisabled:
		return false
	case AuthProviderKeycloak:
		return strings.TrimSpace(c.Keycloak.URL) != ""
	case AuthProviderZitadel:
		return strings.TrimSpace(c.Zitadel.URL) != ""
	default:
		return false
	}
}

// IssuerURL returns the OIDC issuer URL for the selected provider.
func (c AuthConfig) IssuerURL() string {
	switch c.ProviderName() {
	case AuthProviderKeycloak:
		return c.Keycloak.IssuerURL()
	case AuthProviderZitadel:
		return c.Zitadel.IssuerURL()
	default:
		return ""
	}
}

// IssuerURL returns {URL}/realms/{Realm}, or empty when either part is missing.
func (c KeycloakAuthConfig) IssuerURL() string {
	base := strings.TrimRight(strings.TrimSpace(c.URL), "/")
	realm := strings.TrimSpace(c.Realm)
	if base == "" || realm == "" {
		return ""
	}
	return base + "/realms/" + realm
}

// IssuerURL returns the Zitadel OIDC issuer (instance URL).
func (c ZitadelAuthConfig) IssuerURL() string {
	return strings.TrimRight(strings.TrimSpace(c.URL), "/")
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
	attrs := []slog.Attr{
		slog.Bool("enabled", c.Enabled()),
		slog.String("provider", c.ProviderName()),
		slog.String("issuer", c.IssuerURL()),
	}
	switch c.ProviderName() {
	case AuthProviderZitadel:
		attrs = append(attrs,
			slog.String("org_id", c.Zitadel.OrgID),
			slog.String("client_id", c.Zitadel.ClientID),
			slog.Bool("insecure_skip_verify", c.Zitadel.InsecureSkipVerify),
		)
	default:
		attrs = append(attrs,
			slog.String("realm", c.Keycloak.Realm),
			slog.String("client_id", c.Keycloak.ClientID),
			slog.Bool("insecure_skip_verify", c.Keycloak.InsecureSkipVerify),
		)
	}
	return slog.GroupValue(attrs...)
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
