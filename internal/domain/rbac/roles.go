package rbac

import (
	"slices"
)

var (
	RoleAdmin          = NewRole("admin", Permissions{PermissionAll})
	RoleServicesViewer = NewRole("services.viewer", Permissions{PermissionServicesView, PermissionWikiView, PermissionDutyView})
	RoleServicesEditor = NewRole("services.editor", Permissions{PermissionServicesEdit, PermissionWikiEdit, PermissionDutyEdit})
	RoleWikiViewer     = NewRole("wiki.viewer", Permissions{PermissionWikiView})
	RoleWikiEditor     = NewRole("wiki.editor", Permissions{PermissionWikiEdit, PermissionWikiView})
	RoleDutyViewer     = NewRole("duty.viewer", Permissions{PermissionDutyView})
	RoleDutyEditor     = NewRole("duty.editor", Permissions{PermissionDutyEdit, PermissionDutyView})
)

type RoleID string

type Role struct {
	id          RoleID
	permissions Permissions
}

func NewRole(id RoleID, permissions Permissions) *Role {
	return &Role{
		id:          id,
		permissions: permissions,
	}
}

func (r *Role) ID() RoleID { return r.id }

func (r *Role) Permissions() []string { return r.permissions.List() }

func (r *Role) HasPermissions(permissions Permissions) bool {
	return r.permissions.HasPermissions(permissions)
}

type Roles []*Role

func (rs Roles) List() []string {
	list := make([]string, 0, len(rs))
	for _, r := range rs {
		if r == nil {
			continue
		}
		list = append(list, string(r.id))
	}
	return Unique(list)
}

func (rs Roles) ListPermissions() []string {
	perms := Permissions{}
	for _, r := range rs {
		if r == nil {
			continue
		}
		perms = append(perms, r.permissions...)
	}
	return perms.List()
}

func (rs Roles) HasPermissions(permissions Permissions) bool {
	return slices.ContainsFunc(rs, func(r *Role) bool {
		return r != nil && r.HasPermissions(permissions)
	})
}

func Unique[Slice ~[]Type, Type comparable](slice Slice) Slice {
	buffer := make(map[Type]struct{}, len(slice))
	for _, elem := range slice {
		buffer[elem] = struct{}{}
	}
	unique := make(Slice, 0, len(buffer))
	for elem := range buffer {
		unique = append(unique, elem)
	}
	return unique
}
