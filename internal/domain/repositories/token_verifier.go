package repositories

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
)

type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (*rbac.OIDCClaims, error)
}
