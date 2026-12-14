package xerrors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	libxerrors "github.com/vishenosik/xerrors"
)

func TestLocalizableError_Is(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		target error
		want   bool
	}{
		{
			name:   "should return false if the error is not the same",
			err:    libxerrors.Validation("test-1", nil),
			target: libxerrors.Validation("test-2", nil),
			want:   false,
		},
		{
			name:   "should return true if the error is the same",
			err:    libxerrors.Validation("test-1", nil),
			target: libxerrors.Validation("test-1", nil),
			want:   true,
		},
		{
			name:   "should return true if the sentinel error is the same",
			err:    libxerrors.Validation("test-1", nil),
			target: ErrValidation,
			want:   true,
		},
		{
			name:   "should match conflict sentinel",
			err:    ServiceLimitReachedError(10),
			target: ErrConflict,
			want:   true,
		},
		{
			name:   "should match same conflict factory",
			err:    ServiceLimitReachedError(10),
			target: ServiceLimitReachedError(10),
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, errors.Is(tt.err, tt.target))
		})
	}
}
