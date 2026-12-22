package resolver

import (
	"context"

	"github.com/99designs/gqlgen/graphql"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

// knownPermissions maps GraphQL @require strings to canonical permission
// pointers so include-trees (edit→view, all→telegram.settings/branding.settings) apply.
var knownPermissions = map[rbac.PermissionID]*rbac.Permission{
	rbac.PermissionAll.ID():              rbac.PermissionAll,
	rbac.PermissionServicesView.ID():     rbac.PermissionServicesView,
	rbac.PermissionServicesEdit.ID():     rbac.PermissionServicesEdit,
	rbac.PermissionWikiView.ID():         rbac.PermissionWikiView,
	rbac.PermissionWikiEdit.ID():         rbac.PermissionWikiEdit,
	rbac.PermissionDutyView.ID():         rbac.PermissionDutyView,
	rbac.PermissionDutyEdit.ID():         rbac.PermissionDutyEdit,
	rbac.PermissionTelegramSettings.ID(): rbac.PermissionTelegramSettings,
	rbac.PermissionBrandingSettings.ID(): rbac.PermissionBrandingSettings,
}

func permissionByID(id string) (*rbac.Permission, bool) {
	p, ok := knownPermissions[rbac.PermissionID(id)]
	return p, ok
}

// Require is the GraphQL @require directive: field-level permission check.
// Denied fields return ErrPermission (field error), not UserError in a mutation payload.
func Require(ctx context.Context, _ any, next graphql.Resolver, permission string) (any, error) {
	p, ok := permissionByID(permission)
	if !ok {
		return nil, xerrors.ErrPermission
	}
	if !rbac.HasPermissions(ctx, rbac.Permissions{p}) {
		return nil, xerrors.ErrPermission
	}
	return next(ctx)
}
