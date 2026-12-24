package zitadel

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
)

func TestMapRoles(t *testing.T) {
	t.Parallel()

	admin := rbac.RoleAdmin
	viewer := rbac.RoleServicesViewer

	tests := []struct {
		name string
		raw  string
		want []*rbac.Role
	}{
		{
			name: "project roles map",
			raw:  `{"urn:zitadel:iam:org:project:roles":{"admin":{},"services.viewer":{"orgId":"1"}}}`,
			want: []*rbac.Role{admin, viewer},
		},
		{
			name: "flat project roles",
			raw:  `{"urn:zitadel:iam:org:project:roles":{"admin":{}}}`,
			want: []*rbac.Role{admin},
		},
		{
			name: "per-project roles claim",
			raw:  `{"urn:zitadel:iam:org:project:405367326574184451:roles":{"admin":{"405362822797658115":"zitadel.localhost"},"services.viewer":{}}}`,
			want: []*rbac.Role{admin, viewer},
		},
		{
			name: "merges current and per-project claims",
			raw:  `{"urn:zitadel:iam:org:project:roles":{"admin":{}},"urn:zitadel:iam:org:project:123:roles":{"services.viewer":{}}}`,
			want: []*rbac.Role{admin, viewer},
		},
		{
			name: "dedupes the same role from two projects",
			raw:  `{"urn:zitadel:iam:org:project:roles":{"admin":{}},"urn:zitadel:iam:org:project:123:roles":{"admin":{}}}`,
			want: []*rbac.Role{admin},
		},
		{
			name: "ignores unrelated urn claims",
			raw:  `{"urn:zitadel:iam:org:id":"1","urn:zitadel:iam:user:resourceowner:id":"1"}`,
			want: nil,
		},
		{
			name: "missing claim",
			raw:  `{"sub":"user-1"}`,
			want: nil,
		},
		{
			name: "unknown roles dropped",
			raw:  `{"urn:zitadel:iam:org:project:roles":{"custom":{}}}`,
			want: []*rbac.Role{},
		},
		{
			name: "empty payload",
			raw:  ``,
			want: nil,
		},
		{
			name: "invalid json",
			raw:  `{`,
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := MapRoles(json.RawMessage(tc.raw), "devband")
			require.ElementsMatch(t, tc.want, got)
		})
	}
}
