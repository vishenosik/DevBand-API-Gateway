package rbac

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	role1 = NewRole("role.1", Permissions{perm1, perm2})
	role2 = NewRole("role.2", Permissions{permWithFlatIncludes})
	role3 = NewRole("role.3", Permissions{permWithDeepIncludes})
)

func TestRoleID(t *testing.T) {
	t.Parallel()

	role := NewRole("role.1", Permissions{perm1, perm2})
	require.Equal(t, RoleID("role.1"), role.ID())
}

func TestRolePermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		role *Role
		want []string
	}{
		{name: "role-1", role: role1, want: []string{"perm.1", "perm.2"}},
		{name: "role-2", role: role2, want: []string{"perm.3", "perm.1", "perm.2"}},
		{name: "role-3", role: role3, want: []string{"perm.4", "perm.3", "perm.1", "perm.2"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := tc.role.Permissions()
			slices.Sort(list)

			want := tc.want
			slices.Sort(want)

			require.Equal(t, want, list)
		})
	}
}

func TestRoleHasPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		role        *Role
		permissions Permissions
		granted     bool
	}{
		{
			name:        "role has permissions",
			role:        role1,
			permissions: Permissions{perm1, perm2},
			granted:     true,
		},
		{
			name:        "role has middle permission",
			role:        role2,
			permissions: Permissions{permWithFlatIncludes, perm1, perm2},
			granted:     true,
		},
		{
			name:        "role has deep permission",
			role:        role3,
			permissions: Permissions{permWithDeepIncludes, perm1, perm2, permWithFlatIncludes},
			granted:     true,
		},
		{
			name:        "role cannot have other permission",
			role:        role2,
			permissions: Permissions{permWithDeepIncludes},
		},
		{
			name:        "role cannot have other permission",
			role:        role2,
			permissions: Permissions{permWithDeepIncludes},
			granted:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.granted, tc.role.HasPermissions(tc.permissions))
		})
	}
}

func TestRolesList(t *testing.T) {
	t.Parallel()

	roles := Roles{
		role1,
		role2,
		role3,
		role1,
		role2,
	}

	list := roles.List()
	slices.Sort(list)

	want := []string{"role.1", "role.2", "role.3"}
	slices.Sort(want)

	require.Equal(t, want, list)
}

func TestRolesListPermissions(t *testing.T) {
	t.Parallel()

	roles := Roles{
		role1,
		role2,
		role3,
	}

	list := roles.ListPermissions()
	slices.Sort(list)

	want := []string{"perm.1", "perm.2", "perm.3", "perm.4"}
	slices.Sort(want)

	require.Equal(t, want, list)
}

func TestRolesHasPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		roles       Roles
		permissions Permissions
		granted     bool
	}{
		{
			name:        "roles have permissions",
			roles:       Roles{role1, role2},
			permissions: Permissions{perm1, perm2},
			granted:     true,
		},
		{
			name:        "roles do not have permissions",
			roles:       Roles{role1, role2},
			permissions: Permissions{permWithDeepIncludes},
			granted:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.granted, tc.roles.HasPermissions(tc.permissions))
		})
	}
}
