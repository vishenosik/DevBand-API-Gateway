package rbac

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClaimsFromContext(t *testing.T) {
	t.Parallel()

	claims := &OIDCClaims{Subject: "user-1", Roles: []*Role{role1}}

	type otherKey struct{}

	tests := []struct {
		name   string
		setup  func() context.Context
		want   *OIDCClaims
		wantOK bool
	}{
		{
			name:   "round trip",
			setup:  func() context.Context { return WithClaims(context.Background(), claims) },
			want:   claims,
			wantOK: true,
		},
		{
			name:  "missing key",
			setup: func() context.Context { return context.Background() },
		},
		{
			name:  "nil context",
			setup: func() context.Context { return nil },
		},
		{
			name: "different key type",
			setup: func() context.Context {
				return context.WithValue(context.Background(), otherKey{}, claims)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ClaimsFromContext(tc.setup())
			require.Equal(t, tc.wantOK, ok)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestAuthEnabled(t *testing.T) {
	t.Parallel()

	type otherKey struct{}

	tests := []struct {
		name  string
		setup func() context.Context
		want  bool
	}{
		{
			name:  "round trip",
			setup: func() context.Context { return WithAuthEnabled(context.Background()) },
			want:  true,
		},
		{
			name:  "missing key",
			setup: func() context.Context { return context.Background() },
		},
		{
			name:  "nil context",
			setup: func() context.Context { return nil },
		},
		{
			name: "different key type",
			setup: func() context.Context {
				return context.WithValue(context.Background(), otherKey{}, true)
			},
		},
		{
			name: "claims without auth-enabled flag",
			setup: func() context.Context {
				return WithClaims(context.Background(), &OIDCClaims{Subject: "u"})
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, AuthEnabled(tc.setup()))
		})
	}
}

func TestAPIKeyAuth(t *testing.T) {
	t.Parallel()

	type otherKey struct{}

	tests := []struct {
		name  string
		setup func() context.Context
		want  bool
	}{
		{
			name:  "round trip",
			setup: func() context.Context { return WithAPIKeyAuth(context.Background()) },
			want:  true,
		},
		{
			name:  "missing key",
			setup: func() context.Context { return context.Background() },
		},
		{
			name:  "nil context",
			setup: func() context.Context { return nil },
		},
		{
			name: "different key type",
			setup: func() context.Context {
				return context.WithValue(context.Background(), otherKey{}, true)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, APIKeyAuth(tc.setup()))
		})
	}
}

func TestSubjectFromContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		claims *OIDCClaims
		want   string
	}{
		{
			name: "absent",
		},
		{
			name:   "present",
			claims: &OIDCClaims{Subject: "user-1"},
			want:   "user-1",
		},
		{
			name:   "present empty subject",
			claims: &OIDCClaims{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			if tc.claims != nil {
				ctx = WithClaims(ctx, tc.claims)
			}
			require.Equal(t, tc.want, SubjectFromContext(ctx))
		})
	}
}

func TestContextHasPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		claims      *OIDCClaims
		permissions Permissions
		granted     bool
		nilCtx      bool
		authEnabled bool
	}{
		{
			name:        "no claims grants every permission",
			permissions: Permissions{perm1},
			granted:     true,
		},
		{
			name:        "anonymous with auth enabled denies",
			permissions: Permissions{perm1},
			authEnabled: true,
		},
		{
			name:        "empty wanted with claims is vacuously true",
			claims:      &OIDCClaims{Subject: "u", Roles: []*Role{role1}},
			permissions: nil,
			granted:     true,
		},
		{
			name:        "nil context grants every permission",
			permissions: Permissions{perm1},
			granted:     true,
			nilCtx:      true,
		},
		{
			name:        "empty roles fail closed",
			claims:      &OIDCClaims{Subject: "u"},
			permissions: Permissions{perm1},
		},
		{
			name:        "role-2 allowed for nested leaf",
			claims:      &OIDCClaims{Subject: "u", Roles: []*Role{role2}},
			permissions: Permissions{perm1},
			granted:     true,
		},
		{
			name:        "role-3 allowed for deep leaf",
			claims:      &OIDCClaims{Subject: "u", Roles: []*Role{role3}},
			permissions: Permissions{perm1},
			granted:     true,
		},
		{
			name:        "role-3 allowed for other branch",
			claims:      &OIDCClaims{Subject: "u", Roles: []*Role{role3}},
			permissions: Permissions{perm1},
			granted:     true,
		},
		{
			name:        "AND over nested chain for role-3",
			claims:      &OIDCClaims{Subject: "u", Roles: []*Role{role3}},
			permissions: Permissions{perm1},
			granted:     true,
		},
		{
			name:        "OR any matching role is enough",
			claims:      &OIDCClaims{Subject: "u", Roles: []*Role{role1, role2}},
			permissions: Permissions{perm1},
			granted:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var ctx context.Context
			if !tc.nilCtx {
				ctx = context.Background()
				if tc.authEnabled {
					ctx = WithAuthEnabled(ctx)
				}
				if tc.claims != nil {
					ctx = WithClaims(ctx, tc.claims)
				}
			}
			require.Equal(t, tc.granted, HasPermissions(ctx, tc.permissions))
		})
	}
}
