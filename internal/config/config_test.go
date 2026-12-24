package config

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config/tags"
)

func TestAddrParamString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		addr AddrParam
		want string
	}{
		{name: "zero", addr: 0, want: ":0"},
		{name: "http", addr: 80, want: ":80"},
		{name: "default", addr: 8080, want: ":8080"},
		{name: "max uint16", addr: 65535, want: ":65535"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.addr.String())
		})
	}
}

func TestLoadDefaultsFromEnv(t *testing.T) {
	isolateLoad(t)

	cfg, err := Load()
	require.NoError(t, err)

	require.Equal(t, AddrParam(8080), cfg.Server.Addr)
	require.Equal(t, ":8080", cfg.Server.Addr.String())
	require.Empty(t, cfg.Database.URL)
	require.Equal(t, 30*time.Second, cfg.Poller.TickInterval)
	require.Equal(t, time.Hour, cfg.Cleanup.Interval)
	require.Equal(t, 168*time.Hour, cfg.Cleanup.Retention)
	require.Empty(t, cfg.Push.VAPIDPublicKey)
	require.Empty(t, cfg.Push.VAPIDPrivateKey)
	require.Equal(t, "ops@example.com", cfg.Push.VAPIDSubject)
	require.Empty(t, cfg.Notify.GRPCAddr)
	require.True(t, cfg.Notify.GRPCInsecure)
	require.Empty(t, cfg.Notify.APIKey)
	require.Empty(t, cfg.Notify.AMQPURL)
	require.False(t, cfg.Notify.Enabled())
	require.Equal(t, 50, cfg.Services.MaxCount)
	require.Empty(t, cfg.Telegram.BotToken)
	require.Empty(t, cfg.Telegram.SubscribeKey)
	require.Equal(t, "UTC", cfg.Duty.Timezone)
	require.Equal(t, "09:00", cfg.Duty.NotifyAt)
	require.Empty(t, cfg.S3.Endpoint)
	require.Equal(t, "us-east-1", cfg.S3.Region)
	require.Empty(t, cfg.S3.ImagesBucket)
	require.Empty(t, cfg.S3.FilesBucket)
	require.Empty(t, cfg.S3.AccessKey)
	require.Empty(t, cfg.S3.SecretKey)
	require.True(t, cfg.S3.UsePathStyle)
	require.Equal(t, GetBuildInfo(), cfg.Build)
	require.Equal(t, tags.Env, cfg.Build.Env.String())
	require.Equal(t, AuthProviderKeycloak, cfg.Auth.Provider)
	require.Equal(t, AuthProviderKeycloak, cfg.Auth.ProviderName())
	require.Empty(t, cfg.Auth.Keycloak.URL)
	require.Equal(t, DefaultKeycloakRealm, cfg.Auth.Keycloak.Realm)
	require.Equal(t, DefaultKeycloakClientID, cfg.Auth.Keycloak.ClientID)
	require.False(t, cfg.Auth.Keycloak.InsecureSkipVerify)
	require.False(t, cfg.Auth.Enabled())
	require.Empty(t, cfg.Auth.IssuerURL())
}

func TestLoadFromEnvironmentVariables(t *testing.T) {
	isolateLoad(t)

	t.Setenv("HTTP_ADDR", "9090")
	t.Setenv("DATABASE_URL", "postgres://localhost/devband")
	t.Setenv("POLL_TICK_INTERVAL", "15s")
	t.Setenv("CLEANUP_INTERVAL", "2h")
	t.Setenv("CLEANUP_RETENTION", "24h")
	t.Setenv("VAPID_PUBLIC_KEY", "pub")
	t.Setenv("VAPID_PRIVATE_KEY", "priv")
	t.Setenv("VAPID_SUBJECT", "ops@test.example")
	t.Setenv("NOTIFY_GRPC_ADDR", "notify:9090")
	t.Setenv("NOTIFY_GRPC_INSECURE", "false")
	t.Setenv("NOTIFY_API_KEY", "ntf_test-key")
	t.Setenv("NOTIFY_AMQP_URL", "amqp://guest:guest@localhost:5672/")
	t.Setenv("SERVICES_MAX_COUNT", "25")
	t.Setenv("TELEGRAM_BOT_TOKEN", "123456:secret-token")
	t.Setenv("TELEGRAM_SUBSCRIBE_KEY", "subscribe-secret")
	t.Setenv("DUTY_TIMEZONE", "Asia/Yekaterinburg")
	t.Setenv("DUTY_NOTIFY_AT", "10:30")
	t.Setenv("S3_ENDPOINT", "http://localhost:9000")
	t.Setenv("S3_REGION", "eu-central-1")
	t.Setenv("S3_IMAGES_BUCKET", "images")
	t.Setenv("S3_FILES_BUCKET", "files")
	t.Setenv("S3_ACCESS_KEY", "minio")
	t.Setenv("S3_SECRET_KEY", "minio-secret")
	t.Setenv("S3_USE_PATH_STYLE", "true")
	t.Setenv("AUTH_PROVIDER", "keycloak")
	t.Setenv("KEYCLOAK_URL", "http://localhost:8155")
	t.Setenv("KEYCLOAK_REALM", "devband")
	t.Setenv("KEYCLOAK_CLIENT_ID", "devband")
	t.Setenv("KEYCLOAK_INSECURE_SKIP_VERIFY", "true")

	cfg, err := Load()
	require.NoError(t, err)

	require.Equal(t, AddrParam(9090), cfg.Server.Addr)
	require.Equal(t, "postgres://localhost/devband", cfg.Database.URL)
	require.Equal(t, 15*time.Second, cfg.Poller.TickInterval)
	require.Equal(t, 2*time.Hour, cfg.Cleanup.Interval)
	require.Equal(t, 24*time.Hour, cfg.Cleanup.Retention)
	require.Equal(t, "pub", cfg.Push.VAPIDPublicKey)
	require.Equal(t, "priv", cfg.Push.VAPIDPrivateKey)
	require.Equal(t, "ops@test.example", cfg.Push.VAPIDSubject)
	require.Equal(t, "notify:9090", cfg.Notify.GRPCAddr)
	require.False(t, cfg.Notify.GRPCInsecure)
	require.Equal(t, "ntf_test-key", cfg.Notify.APIKey)
	require.Equal(t, "amqp://guest:guest@localhost:5672/", cfg.Notify.AMQPURL)
	require.True(t, cfg.Notify.Enabled())
	require.Equal(t, 25, cfg.Services.MaxCount)
	require.Equal(t, "123456:secret-token", cfg.Telegram.BotToken)
	require.Equal(t, "subscribe-secret", cfg.Telegram.SubscribeKey)
	require.Equal(t, "Asia/Yekaterinburg", cfg.Duty.Timezone)
	require.Equal(t, "10:30", cfg.Duty.NotifyAt)
	require.Equal(t, "http://localhost:9000", cfg.S3.Endpoint)
	require.Equal(t, "eu-central-1", cfg.S3.Region)
	require.Equal(t, "images", cfg.S3.ImagesBucket)
	require.Equal(t, "files", cfg.S3.FilesBucket)
	require.Equal(t, "minio", cfg.S3.AccessKey)
	require.Equal(t, "minio-secret", cfg.S3.SecretKey)
	require.True(t, cfg.S3.UsePathStyle)
	require.Equal(t, AuthProviderKeycloak, cfg.Auth.Provider)
	require.Equal(t, "http://localhost:8155", cfg.Auth.Keycloak.URL)
	require.Equal(t, "devband", cfg.Auth.Keycloak.Realm)
	require.Equal(t, "devband", cfg.Auth.Keycloak.ClientID)
	require.True(t, cfg.Auth.Keycloak.InsecureSkipVerify)
	require.True(t, cfg.Auth.Enabled())
	require.Equal(t, "http://localhost:8155/realms/devband", cfg.Auth.IssuerURL())
}

func TestTelegramSecretsAreRedactedFromLogs(t *testing.T) {
	t.Parallel()

	cfg := Config{
		Telegram: TelegramConfig{
			BotToken:     "123456:secret-token",
			SubscribeKey: "subscribe-secret",
		},
	}

	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, nil)
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "loaded config", 0)
	record.AddAttrs(slog.Any("config", cfg))
	require.NoError(t, handler.Handle(context.Background(), record))

	logged := buf.String()
	require.NotContains(t, logged, "123456:secret-token")
	require.NotContains(t, logged, "subscribe-secret")
	require.Contains(t, logged, "bot_token_configured=true")
	require.Contains(t, logged, "subscribe_key_configured=true")

	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "123456:secret-token")
	require.NotContains(t, string(raw), "subscribe-secret")
}

func TestNotifySecretsAreRedactedFromLogs(t *testing.T) {
	t.Parallel()

	cfg := Config{
		Notify: NotifyConfig{
			GRPCAddr:     "notify:9090",
			GRPCInsecure: true,
			APIKey:       "ntf_secret-key",
			AMQPURL:      "amqp://guest:super-secret@localhost:5672/",
		},
	}

	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, nil)
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "loaded config", 0)
	record.AddAttrs(slog.Any("config", cfg))
	require.NoError(t, handler.Handle(context.Background(), record))

	logged := buf.String()
	require.NotContains(t, logged, "ntf_secret-key")
	require.NotContains(t, logged, "super-secret")
	require.Contains(t, logged, "api_key_configured=true")
	require.Contains(t, logged, "amqp_url_configured=true")
	require.Contains(t, logged, "enabled=true")

	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "ntf_secret-key")
	require.NotContains(t, string(raw), "super-secret")
}

func TestNotifyConfigEnabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  NotifyConfig
		want bool
	}{
		{
			name: "complete",
			cfg: NotifyConfig{
				GRPCAddr: "notify:9090",
				APIKey:   "ntf_key",
				AMQPURL:  "amqp://localhost/",
			},
			want: true,
		},
		{name: "empty", cfg: NotifyConfig{}},
		{
			name: "missing api key",
			cfg: NotifyConfig{
				GRPCAddr: "notify:9090",
				AMQPURL:  "amqp://localhost/",
			},
		},
		{
			name: "whitespace ignored",
			cfg: NotifyConfig{
				GRPCAddr: "  ",
				APIKey:   "ntf_key",
				AMQPURL:  "amqp://localhost/",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.cfg.Enabled())
		})
	}
}

func TestS3SecretsAreRedactedFromLogs(t *testing.T) {
	t.Parallel()

	cfg := Config{
		S3: S3Config{
			Endpoint:  "http://localhost:9000",
			AccessKey: "minio-access",
			SecretKey: "minio-secret",
		},
	}

	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, nil)
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "loaded config", 0)
	record.AddAttrs(slog.Any("config", cfg))
	require.NoError(t, handler.Handle(context.Background(), record))

	logged := buf.String()
	require.NotContains(t, logged, "minio-access")
	require.NotContains(t, logged, "minio-secret")
	require.Contains(t, logged, "access_key_configured=true")
	require.Contains(t, logged, "secret_key_configured=true")

	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "minio-access")
	require.NotContains(t, string(raw), "minio-secret")
}

func TestLoadFromDotEnvFile(t *testing.T) {
	isolateLoad(t)

	content := "" +
		"HTTP_ADDR=7777\n" +
		"DATABASE_URL=postgres://file/db\n" +
		"POLL_TICK_INTERVAL=45s\n" +
		"CLEANUP_INTERVAL=3h\n" +
		"CLEANUP_RETENTION=48h\n" +
		"VAPID_PUBLIC_KEY=file-pub\n" +
		"VAPID_PRIVATE_KEY=file-priv\n" +
		"VAPID_SUBJECT=file@example.com\n" +
		"SERVICES_MAX_COUNT=10\n"
	require.NoError(t, os.WriteFile(filepath.Join(".", ".env"), []byte(content), 0o600))

	cfg, err := Load()
	require.NoError(t, err)

	require.Equal(t, AddrParam(7777), cfg.Server.Addr)
	require.Equal(t, "postgres://file/db", cfg.Database.URL)
	require.Equal(t, 45*time.Second, cfg.Poller.TickInterval)
	require.Equal(t, 3*time.Hour, cfg.Cleanup.Interval)
	require.Equal(t, 48*time.Hour, cfg.Cleanup.Retention)
	require.Equal(t, "file-pub", cfg.Push.VAPIDPublicKey)
	require.Equal(t, "file-priv", cfg.Push.VAPIDPrivateKey)
	require.Equal(t, "file@example.com", cfg.Push.VAPIDSubject)
	require.Equal(t, 10, cfg.Services.MaxCount)
}

func TestLoadInvalidEnv(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{name: "invalid duration", key: "POLL_TICK_INTERVAL", val: "not-a-duration"},
		{name: "invalid cleanup interval", key: "CLEANUP_INTERVAL", val: "xyz"},
		{name: "invalid port", key: "HTTP_ADDR", val: "abc"},
		{name: "port overflow", key: "HTTP_ADDR", val: "70000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			isolateLoad(t)
			t.Setenv(tc.key, tc.val)

			_, err := Load()
			require.Error(t, err)
			require.ErrorContains(t, err, "read environment")
		})
	}
}

func TestAuthConfig(t *testing.T) {
	t.Parallel()

	t.Run("enabled for keycloak url", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{
			Provider: AuthProviderKeycloak,
			Keycloak: KeycloakAuthConfig{URL: "http://localhost:8155", Realm: "devband"},
		}
		require.True(t, cfg.Enabled())
		require.Equal(t, "http://localhost:8155/realms/devband", cfg.IssuerURL())
		require.NoError(t, cfg.Validate())
	})

	t.Run("disabled when keycloak url empty", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{Provider: AuthProviderKeycloak, Keycloak: KeycloakAuthConfig{Realm: "devband"}}
		require.False(t, cfg.Enabled())
		require.Empty(t, cfg.IssuerURL())
		require.NoError(t, cfg.Validate())
	})

	t.Run("default provider is keycloak", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{Keycloak: KeycloakAuthConfig{URL: "http://kc", Realm: "devband"}}
		require.Equal(t, AuthProviderKeycloak, cfg.ProviderName())
		require.True(t, cfg.Enabled())
		require.Equal(t, "http://kc/realms/devband", cfg.IssuerURL())
	})

	t.Run("issuer trims trailing slash", func(t *testing.T) {
		t.Parallel()
		cfg := KeycloakAuthConfig{URL: "http://localhost:8155/", Realm: "devband"}
		require.Equal(t, "http://localhost:8155/realms/devband", cfg.IssuerURL())
	})

	t.Run("issuer empty without realm", func(t *testing.T) {
		t.Parallel()
		cfg := KeycloakAuthConfig{URL: "http://localhost:8155"}
		require.Empty(t, cfg.IssuerURL())
	})

	t.Run("zitadel disabled without url", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{Provider: AuthProviderZitadel}
		require.False(t, cfg.Enabled())
		require.Empty(t, cfg.IssuerURL())
		require.NoError(t, cfg.Validate())
	})

	t.Run("zitadel enabled with url", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{
			Provider: AuthProviderZitadel,
			Zitadel:  ZitadelAuthConfig{URL: "https://zitadel.example", ClientID: "spa"},
		}
		require.True(t, cfg.Enabled())
		require.Equal(t, "https://zitadel.example", cfg.IssuerURL())
		require.NoError(t, cfg.Validate())
	})

	t.Run("disabled provider", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{
			Provider: AuthProviderDisabled,
			Keycloak: KeycloakAuthConfig{URL: "http://localhost:8155", Realm: "devband"},
		}
		require.False(t, cfg.Enabled())
		require.Empty(t, cfg.IssuerURL())
		require.NoError(t, cfg.Validate())
	})

	t.Run("unknown provider", func(t *testing.T) {
		t.Parallel()
		cfg := AuthConfig{Provider: "ldap"}
		require.Equal(t, "ldap", cfg.ProviderName())
		require.False(t, cfg.Enabled())
		require.ErrorContains(t, cfg.Validate(), "unknown auth provider")
		require.ErrorContains(t, cfg.Validate(), "ldap")
	})
}

func TestAuthConfigLogValue(t *testing.T) {
	t.Parallel()

	cfg := Config{
		Auth: AuthConfig{
			Provider: AuthProviderKeycloak,
			Keycloak: KeycloakAuthConfig{
				URL:      "http://localhost:8155",
				Realm:    "devband",
				ClientID: "devband",
			},
		},
	}

	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, nil)
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "loaded config", 0)
	record.AddAttrs(slog.Any("config", cfg))
	require.NoError(t, handler.Handle(context.Background(), record))

	logged := buf.String()
	require.Contains(t, logged, "enabled=true")
	require.Contains(t, logged, "provider=keycloak")
	require.Contains(t, logged, "realm=devband")
	require.Contains(t, logged, "client_id=devband")
}

func isolateLoad(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, key := range []string{
		"HTTP_ADDR",
		"DATABASE_URL",
		"POLL_TICK_INTERVAL",
		"CLEANUP_INTERVAL",
		"CLEANUP_RETENTION",
		"VAPID_PUBLIC_KEY",
		"VAPID_PRIVATE_KEY",
		"VAPID_SUBJECT",
		"NOTIFY_GRPC_ADDR",
		"NOTIFY_GRPC_INSECURE",
		"NOTIFY_API_KEY",
		"NOTIFY_AMQP_URL",
		"SERVICES_MAX_COUNT",
		"TELEGRAM_BOT_TOKEN",
		"TELEGRAM_SUBSCRIBE_KEY",
		"DUTY_TIMEZONE",
		"DUTY_NOTIFY_AT",
		"S3_ENDPOINT",
		"S3_REGION",
		"S3_IMAGES_BUCKET",
		"S3_FILES_BUCKET",
		"S3_ACCESS_KEY",
		"S3_SECRET_KEY",
		"S3_USE_PATH_STYLE",
		"AUTH_PROVIDER",
		"KEYCLOAK_URL",
		"KEYCLOAK_REALM",
		"KEYCLOAK_CLIENT_ID",
		"KEYCLOAK_INSECURE_SKIP_VERIFY",
		"ZITADEL_URL",
		"ZITADEL_ORG_ID",
		"ZITADEL_CLIENT_ID",
		"ZITADEL_INSECURE_SKIP_VERIFY",
	} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}
