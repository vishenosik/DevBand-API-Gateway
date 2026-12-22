package rbac

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	perm1 = NewPermission("perm.1", nil)
	perm2 = NewPermission("perm.2", nil)

	permWithFlatIncludes = NewPermission("perm.3", Permissions{
		perm1,
		perm2,
	})

	permWithDeepIncludes = NewPermission("perm.4", Permissions{
		permWithFlatIncludes,
		perm1,
		perm2,
	})

	permNone = NewPermission("perm.5", nil)
)

func TestPermissionID(t *testing.T) {
	t.Parallel()

	perm := NewPermission("perm.svc-1.1", nil)
	require.Equal(t, PermissionID("perm.svc-1.1"), perm.ID())
}

func TestNewPermissionIndexes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		holder Permissions
		want   []string
	}{
		{
			name:   "straight case",
			holder: Permissions{perm1, perm2},
			want:   []string{"perm.1", "perm.2"},
		},
		{
			name:   "flat includes case",
			holder: Permissions{permWithFlatIncludes},
			want:   []string{"perm.3", "perm.1", "perm.2"},
		},
		{
			name:   "deep includes case",
			holder: Permissions{permWithDeepIncludes},
			want:   []string{"perm.4", "perm.3", "perm.1", "perm.2"},
		},
		{
			name:   "complex role",
			holder: Permissions{permWithDeepIncludes, permNone},
			want:   []string{"perm.4", "perm.3", "perm.1", "perm.2", "perm.5"},
		},
		{
			name:   "complex role with duplicates",
			holder: Permissions{permWithDeepIncludes, perm1, perm2, permNone},
			want:   []string{"perm.4", "perm.3", "perm.1", "perm.2", "perm.5"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := tc.holder.List()
			slices.Sort(list)

			want := tc.want
			slices.Sort(want)

			require.Equal(t, want, list)
		})
	}
}

func TestHasPermission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		holder  Permissions
		want    *Permission
		granted bool
	}{
		{
			name:    "straight case",
			holder:  Permissions{perm1, perm2},
			want:    perm1,
			granted: true,
		},
		{
			name:    "flat includes case",
			holder:  Permissions{permWithFlatIncludes},
			want:    perm1,
			granted: true,
		},
		{
			name:    "deep includes case",
			holder:  Permissions{permWithDeepIncludes},
			want:    perm1,
			granted: true,
		},
		{
			name:    "not granted case",
			holder:  Permissions{perm1},
			want:    perm2,
			granted: false,
		},
		{
			name:    "not granted flat includes case",
			holder:  Permissions{perm2},
			want:    permWithFlatIncludes,
			granted: false,
		},
		{
			name:    "not granted deep includes case",
			holder:  Permissions{perm2},
			want:    permWithDeepIncludes,
			granted: false,
		},
		{
			name:    "not granted complex role",
			holder:  Permissions{permNone},
			want:    permWithDeepIncludes,
			granted: false,
		},
		{
			name:    "not granted complex role with flat includes",
			holder:  Permissions{permWithDeepIncludes},
			want:    permNone,
			granted: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.granted, tc.holder.HasPermission(tc.want))
		})
	}
}

func TestPermissionAllIncludesTelegramSettings(t *testing.T) {
	t.Parallel()

	holder := Permissions{PermissionAll}
	require.True(t, holder.HasPermission(PermissionTelegramSettings))
	require.True(t, holder.HasPermission(PermissionBrandingSettings))
	require.True(t, holder.HasPermission(PermissionServicesEdit))
	require.True(t, holder.HasPermission(PermissionWikiEdit))
	require.True(t, holder.HasPermission(PermissionDutyEdit))
	require.True(t, holder.HasPermission(PermissionDutyView))

	list := holder.List()
	require.Contains(t, list, string(PermissionTelegramSettings.ID()))
	require.Contains(t, list, string(PermissionDutyView.ID()))
	require.Contains(t, list, string(PermissionBrandingSettings.ID()))
	require.True(t, RoleAdmin.HasPermissions(Permissions{PermissionTelegramSettings}))
	require.True(t, RoleAdmin.HasPermissions(Permissions{PermissionBrandingSettings}))
	require.False(t, RoleServicesEditor.HasPermissions(Permissions{PermissionBrandingSettings}))
	require.False(t, RoleServicesViewer.HasPermissions(Permissions{PermissionBrandingSettings}))
}

func TestServicesRolesIncludeDuty(t *testing.T) {
	t.Parallel()

	require.True(t, RoleServicesViewer.HasPermissions(Permissions{PermissionDutyView}))
	require.False(t, RoleServicesViewer.HasPermissions(Permissions{PermissionDutyEdit}))
	require.True(t, RoleServicesEditor.HasPermissions(Permissions{PermissionDutyEdit, PermissionDutyView}))
	require.False(t, RoleDutyViewer.HasPermissions(Permissions{PermissionServicesView}))
	require.False(t, RoleDutyEditor.HasPermissions(Permissions{PermissionServicesEdit}))
	require.True(t, RoleDutyEditor.HasPermissions(Permissions{PermissionDutyView}))
}

func TestHasPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		holder  Permissions
		wanted  Permissions
		granted bool
	}{
		{
			name:    "empty wanted is vacuously true",
			holder:  Permissions{perm1},
			wanted:  Permissions{},
			granted: true,
		},
		{
			name:    "nil wanted is vacuously true",
			holder:  Permissions{perm1},
			wanted:  nil,
			granted: true,
		},
		{
			name:    "empty holder empty wanted",
			holder:  nil,
			wanted:  nil,
			granted: true,
		},
		{
			name:    "empty holder with wanted",
			holder:  nil,
			wanted:  Permissions{perm1},
			granted: false,
		},
		{
			name:    "granted flat includes case",
			holder:  Permissions{permWithFlatIncludes},
			wanted:  Permissions{perm1, perm2},
			granted: true,
		},
		{
			name:    "granted deep includes case",
			holder:  Permissions{permWithDeepIncludes},
			wanted:  Permissions{perm1, perm2, permWithFlatIncludes},
			granted: true,
		},
		{
			name:    "holder cannot satisfy wanted",
			holder:  Permissions{permWithFlatIncludes},
			wanted:  Permissions{perm2, permWithFlatIncludes, permWithDeepIncludes},
			granted: false,
		},
		{
			name:    "not granted complex permission",
			holder:  Permissions{permWithDeepIncludes},
			wanted:  Permissions{perm1, perm2, permWithFlatIncludes, permNone},
			granted: false,
		},
		{
			name:    "granted complex permission",
			holder:  Permissions{permWithDeepIncludes, permNone},
			wanted:  Permissions{perm1, perm2, permWithFlatIncludes, permNone},
			granted: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.granted, tc.holder.HasPermissions(tc.wanted))
		})
	}
}
