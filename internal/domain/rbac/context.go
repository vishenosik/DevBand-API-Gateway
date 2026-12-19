package rbac

import (
	"context"
)

type claimsKey struct{}

type authEnabledKey struct{}

type apiKeyAuthKey struct{}

// WithClaims stores verified OIDC claims in the request context.
func WithClaims(ctx context.Context, claims *OIDCClaims) context.Context {
	return context.WithValue(ctx, claimsKey{}, claims)
}

// WithAuthEnabled marks the request as running with authentication enabled
// (OIDC verifier is configured), even when claims are absent.
func WithAuthEnabled(ctx context.Context) context.Context {
	return context.WithValue(ctx, authEnabledKey{}, true)
}

// WithAPIKeyAuth marks the request as authenticated by a first-party API key.
func WithAPIKeyAuth(ctx context.Context) context.Context {
	return context.WithValue(ctx, apiKeyAuthKey{}, true)
}

// APIKeyAuth reports whether the request was authenticated by an API key.
func APIKeyAuth(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	ok, typed := ctx.Value(apiKeyAuthKey{}).(bool)
	return typed && ok
}

// AuthEnabled reports whether authentication is enabled for this request.
func AuthEnabled(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	enabled, ok := ctx.Value(authEnabledKey{}).(bool)
	return ok && enabled
}

// ClaimsFromContext returns verified claims when present.
func ClaimsFromContext(ctx context.Context) (*OIDCClaims, bool) {
	if ctx == nil {
		return nil, false
	}
	claims, ok := ctx.Value(claimsKey{}).(*OIDCClaims)
	return claims, ok
}

// SubjectFromContext returns the JWT subject, or empty if auth claims are absent.
func SubjectFromContext(ctx context.Context) string {
	claims, ok := ClaimsFromContext(ctx)
	if !ok {
		return ""
	}
	return claims.Subject
}

// HasPermissions reports whether the request may use the given permissions.
// No claims and auth disabled grants every permission.
// No claims with AuthEnabled (anonymous) denies.
// Claims present fail closed: only mapped client roles count.
func HasPermissions(ctx context.Context, permissions Permissions) bool {
	claims, ok := ClaimsFromContext(ctx)
	if !ok {
		return !AuthEnabled(ctx)
	}
	for _, role := range claims.Roles {
		if role == nil {
			continue
		}
		if role.HasPermissions(permissions) {
			return true
		}
	}
	return false
}

// HasAnyPermissions reports whether the request has at least one of the given permissions.
func HasAnyPermissions(ctx context.Context, permissions Permissions) bool {
	for _, permission := range permissions {
		if permission == nil {
			continue
		}
		if HasPermissions(ctx, Permissions{permission}) {
			return true
		}
	}
	return false
}
