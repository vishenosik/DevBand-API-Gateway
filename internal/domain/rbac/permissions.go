package rbac

import (
	"iter"
	"maps"
	"slices"
)

var (
	PermissionServicesView = NewPermission("services.view", nil)
	PermissionServicesEdit = NewPermission("services.edit", Permissions{
		PermissionServicesView,
	})
	PermissionWikiView = NewPermission("wiki.view", nil)
	PermissionWikiEdit = NewPermission("wiki.edit", Permissions{
		PermissionWikiView,
	})
	PermissionDutyView = NewPermission("duty.view", nil)
	PermissionDutyEdit = NewPermission("duty.edit", Permissions{
		PermissionDutyView,
	})
	PermissionTelegramSettings = NewPermission("telegram.settings", nil)
	PermissionBrandingSettings = NewPermission("branding.settings", nil)

	PermissionAll = NewPermission("all", Permissions{
		PermissionServicesEdit,
		PermissionWikiEdit,
		PermissionDutyEdit,
		PermissionTelegramSettings,
		PermissionBrandingSettings,
	})
)

type PermissionID string

func (pid PermissionID) String() string { return string(pid) }

type Permission struct {
	id       PermissionID
	includes Permissions
	index    map[PermissionID]struct{}
}

type Permissions []*Permission

func NewPermission(id PermissionID, includes Permissions) *Permission {
	p := &Permission{
		id:       id,
		includes: includes,
		index:    make(map[PermissionID]struct{}),
	}
	p.index[id] = struct{}{}
	for _, include := range includes {
		if include == nil {
			continue
		}
		for includedID := range include.index {
			p.index[includedID] = struct{}{}
		}
	}

	return p
}

func (p *Permission) ID() PermissionID { return p.id }

func (ps Permissions) HasPermission(permission *Permission) bool {
	if permission == nil {
		return false
	}
	for _, p := range ps {
		if p == nil {
			continue
		}
		if _, ok := p.index[permission.id]; ok {
			return true
		}
	}
	return false
}

func (ps Permissions) HasPermissions(permissions Permissions) bool {
	for _, permission := range permissions {
		if !ps.HasPermission(permission) {
			return false
		}
	}
	return true
}

func (ps Permissions) List() []string {
	seen := make(map[PermissionID]struct{})

	for _, permission := range ps {
		if permission == nil {
			continue
		}
		maps.Insert(seen, maps.All(permission.index))
	}

	if len(seen) == 0 {
		return []string{}
	}

	return slices.Collect(Convert(maps.Keys(seen), func(id PermissionID) string {
		return string(id)
	}))
}

func Convert[In, Out any](iter iter.Seq[In], fn func(In) Out) iter.Seq[Out] {
	return func(yield func(Out) bool) {
		iter(func(in In) bool {
			return yield(fn(in))
		})
	}
}
