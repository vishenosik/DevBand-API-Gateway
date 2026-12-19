package xerrors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommonValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		sentinel error
	}{
		{name: "created at required", err: CreatedAtRequiredError(), sentinel: ErrValidation},
		{name: "updated at required", err: UpdatedAtRequiredError(), sentinel: ErrValidation},
		{name: "created after updated", err: CreatedAtAfterUpdatedAtError(), sentinel: ErrValidation},
		{name: "invalid request body", err: InvalidRequestBodyError(), sentinel: ErrValidation},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Error(t, tc.err)
			require.True(t, errors.Is(tc.err, tc.sentinel))
			require.NotEmpty(t, ToI18nID(tc.err))
		})
	}
}
