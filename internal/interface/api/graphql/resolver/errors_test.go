package resolver

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestNilIfNotFound(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "not found returns nil",
			err:  xerrors.ErrNotFound,
			want: nil,
		},
		{
			name: "wrapped not found returns nil",
			err:  errors.Join(errors.New("context"), xerrors.ErrNotFound),
			want: nil,
		},
		{
			name: "other error preserved",
			err:  xerrors.ErrValidation,
			want: xerrors.ErrValidation,
		},
		{
			name: "nil error stays nil",
			err:  nil,
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := nilIfNotFound(tc.err)
			require.ErrorIs(t, got, tc.want)
		})
	}
}
