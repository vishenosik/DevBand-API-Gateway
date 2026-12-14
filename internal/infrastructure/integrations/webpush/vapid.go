package webpush

import (
	"crypto/elliptic"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strings"

	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

// normalizeVAPIDSubject prepares the subscriber value for webpush-go.
// The library prepends "mailto:" to any value that does not start with "https:",
// so a config value like "mailto:user@example.com" would become an invalid
// "mailto:mailto:user@example.com" JWT sub claim rejected by Apple (BadJwtToken).
func normalizeVAPIDSubject(subject string) string {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return "ops@example.com"
	}
	if strings.HasPrefix(subject, "https://") || strings.HasPrefix(subject, "http://") {
		return subject
	}
	return strings.TrimPrefix(subject, "mailto:")
}

//nolint:staticcheck
func validateVAPIDKeyPair(publicKey, privateKey string) error {
	pubBytes, err := decodeVapidKey(publicKey)
	if err != nil {
		return fmt.Errorf("decode VAPID public key: %w", err)
	}
	privBytes, err := decodeVapidKey(privateKey)
	if err != nil {
		return fmt.Errorf("decode VAPID private key: %w", err)
	}

	curve := elliptic.P256()

	x, y := curve.ScalarMult(curve.Params().Gx, curve.Params().Gy, privBytes)
	derived := elliptic.Marshal(curve, x, y)
	if len(pubBytes) != len(derived) {
		return fmt.Errorf("VAPID public key does not match private key")
	}
	for i := range pubBytes {
		if pubBytes[i] != derived[i] {
			return fmt.Errorf("VAPID public key does not match private key")
		}
	}
	return nil
}

func decodeVapidKey(key string) ([]byte, error) {
	bytes, err := base64.URLEncoding.DecodeString(key)
	if err == nil {
		return bytes, nil
	}
	return base64.RawURLEncoding.DecodeString(key)
}

func logVAPIDKeyPairWarning(publicKey, privateKey string) {
	if err := validateVAPIDKeyPair(publicKey, privateKey); err != nil {
		slog.Warn("VAPID key pair validation failed", logs.Error(err))
	}
}
