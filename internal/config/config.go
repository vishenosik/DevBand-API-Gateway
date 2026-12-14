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
	Telegram TelegramConfig
	Services ServicesConfig
	Duty     DutyConfig
	S3       S3Config
}

type AddrParam uint16

func (a AddrParam) String() string {
	return fmt.Sprintf(":%d", a)
}

type ServerConfig struct {
	// HTTP server listen address.
	Addr AddrParam `env:"HTTP_ADDR" env-default:"8080"`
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
		slog.Any("telegram", c.Telegram),
		slog.Any("services", c.Services),
		slog.Any("duty", c.Duty),
		slog.Any("s3", c.S3),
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
