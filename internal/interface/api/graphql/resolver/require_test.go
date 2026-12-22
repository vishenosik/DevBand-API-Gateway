package resolver

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestRequireDirective(t *testing.T) {
	t.Parallel()

	view := string(rbac.PermissionServicesView.ID())
	edit := string(rbac.PermissionServicesEdit.ID())
	wikiView := string(rbac.PermissionWikiView.ID())
	wikiEdit := string(rbac.PermissionWikiEdit.ID())
	dutyView := string(rbac.PermissionDutyView.ID())
	dutyEdit := string(rbac.PermissionDutyEdit.ID())
	telegram := string(rbac.PermissionTelegramSettings.ID())
	branding := string(rbac.PermissionBrandingSettings.ID())

	nextOK := func(called *bool) func(context.Context) (any, error) {
		return func(context.Context) (any, error) {
			*called = true
			return "ok", nil
		}
	}

	t.Run("auth off allows", func(t *testing.T) {
		t.Parallel()
		called := false
		res, err := Require(context.Background(), nil, nextOK(&called), view)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("unknown permission is denied", func(t *testing.T) {
		t.Parallel()
		called := false
		res, err := Require(context.Background(), nil, nextOK(&called), "not.a.permission")
		require.Nil(t, res)
		require.ErrorIs(t, err, xerrors.ErrPermission)
		require.False(t, called)
	})

	t.Run("missing permission is field error", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleServicesViewer},
		})
		res, err := Require(ctx, nil, nextOK(&called), edit)
		require.Nil(t, res)
		require.ErrorIs(t, err, xerrors.ErrPermission)
		require.False(t, called)
		require.False(t, errors.Is(err, xerrors.ErrAuth))
	})

	t.Run("granted permission runs next", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleServicesEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), edit)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("editor include tree grants view", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleServicesEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), view)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("wiki editor include tree grants wiki view", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleWikiEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), wikiView)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("wiki viewer denied wiki edit", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleWikiViewer},
		})
		res, err := Require(ctx, nil, nextOK(&called), wikiEdit)
		require.Nil(t, res)
		require.ErrorIs(t, err, xerrors.ErrPermission)
		require.False(t, called)
	})

	t.Run("services editor denied wiki edit", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleServicesEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), wikiEdit)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("duty editor include tree grants duty view", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleDutyEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), dutyView)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("duty viewer denied duty edit", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleDutyViewer},
		})
		res, err := Require(ctx, nil, nextOK(&called), dutyEdit)
		require.Nil(t, res)
		require.ErrorIs(t, err, xerrors.ErrPermission)
		require.False(t, called)
	})

	t.Run("wiki editor denied duty edit", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleWikiEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), dutyEdit)
		require.Nil(t, res)
		require.ErrorIs(t, err, xerrors.ErrPermission)
		require.False(t, called)
	})

	t.Run("admin include tree grants telegram settings", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleAdmin},
		})
		res, err := Require(ctx, nil, nextOK(&called), telegram)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("admin include tree grants branding settings", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleAdmin},
		})
		res, err := Require(ctx, nil, nextOK(&called), branding)
		require.NoError(t, err)
		require.Equal(t, "ok", res)
		require.True(t, called)
	})

	t.Run("editor denied branding settings", func(t *testing.T) {
		t.Parallel()
		called := false
		ctx := rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
			Subject: "u",
			Roles:   rbac.Roles{rbac.RoleServicesEditor},
		})
		res, err := Require(ctx, nil, nextOK(&called), branding)
		require.Nil(t, res)
		require.ErrorIs(t, err, xerrors.ErrPermission)
		require.False(t, called)
	})
}
