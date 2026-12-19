package xerrors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToGQLCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "validation", err: ErrValidation, want: "VALIDATION_ERROR"},
		{name: "not found", err: ErrNotFound, want: "NOT_FOUND"},
		{name: "auth", err: ErrAuth, want: "AUTH_ERROR"},
		{name: "permission", err: ErrPermission, want: "PERMISSION_ERROR"},
		{name: "conflict", err: ErrConflict, want: "CONFLICT_ERROR"},
		{name: "dependency", err: ErrDependency, want: "DEPENDENCY_ERROR"},
		{name: "rate limit", err: ErrRateLimit, want: "RATE_LIMIT_ERROR"},
		{name: "timeout", err: ErrTimeout, want: "TIMEOUT_ERROR"},
		{name: "wrapped validation", err: errors.Join(errors.New("wrap"), InvalidRequestBodyError()), want: "VALIDATION_ERROR"},
		{name: "unknown", err: errors.New("boom"), want: "INTERNAL_ERROR"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ToGQLCode(tc.err))
		})
	}
}
