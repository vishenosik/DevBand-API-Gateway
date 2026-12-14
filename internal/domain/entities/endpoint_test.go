package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestNewEndpointSetsFields(t *testing.T) {
	t.Parallel()

	variants := validEndpointVariants()
	e := NewEndpoint(variants)

	require.NotEqual(t, uuid.Nil, e.ID())
	require.False(t, e.CreatedAt().IsZero())
	require.Equal(t, e.CreatedAt(), e.UpdatedAt())
	require.Equal(t, time.UTC, e.CreatedAt().Location())
	require.Equal(t, time.UTC, e.UpdatedAt().Location())
	require.Equal(t, variants.ServiceID, e.ServiceID())
	require.Equal(t, variants.Name, e.Name())
	require.Equal(t, variants.Path, e.Path())
	require.Equal(t, variants.Enabled, e.Enabled())
	require.Equal(t, []int32{200}, e.ExpectedHTTPStatusCodes())
}

func TestNewEndpointPreservesDisabled(t *testing.T) {
	t.Parallel()

	variants := validEndpointVariants()
	variants.Enabled = false

	e := NewEndpoint(variants)
	require.False(t, e.Enabled())

	got, err := NewValidated(e)
	require.NoError(t, err)
	require.True(t, got.IsValid())
	require.False(t, got.Value.Enabled())
}

func TestCreatedEndpointRestoresIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 5, 2, 0, 0, 0, 0, time.UTC)

	e := NewEndpoint(validEndpointVariants(), CreatedEndpoint(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, e.ID())
	require.Equal(t, createdAt, e.CreatedAt())
	require.Equal(t, updatedAt, e.UpdatedAt())
}

func TestNewValidatedEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants EndpointVariants
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validEndpointVariants(),
		},
		{
			name: "defaults expected status to 200 when omitted",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "health",
				Path:      "/health",
			},
		},
		{
			name: "accepts expected 403",
			variants: EndpointVariants{
				ServiceID:               uuid.Must(uuid.NewV7()),
				Name:                    "forbidden",
				Path:                    "/secret",
				ExpectedHTTPStatusCodes: []int32{403},
			},
		},
		{
			name: "accepts multiple expected codes",
			variants: EndpointVariants{
				ServiceID:               uuid.Must(uuid.NewV7()),
				Name:                    "auth",
				Path:                    "/login",
				ExpectedHTTPStatusCodes: []int32{200, 403},
			},
		},
		{
			name: "rejects expected status 99",
			variants: EndpointVariants{
				ServiceID:               uuid.Must(uuid.NewV7()),
				Name:                    "health",
				Path:                    "/health",
				ExpectedHTTPStatusCodes: []int32{99},
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "rejects expected status 600",
			variants: EndpointVariants{
				ServiceID:               uuid.Must(uuid.NewV7()),
				Name:                    "health",
				Path:                    "/health",
				ExpectedHTTPStatusCodes: []int32{600},
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "root path",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "root",
				Path:      "/",
			},
		},
		{
			name: "nested path",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "health",
				Path:      "/api/v1/health",
			},
		},
		{
			name: "nil service id",
			variants: EndpointVariants{
				Name: "health",
				Path: "/health",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "empty name",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Path:      "/health",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "whitespace name",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "  ",
				Path:      "/health",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "empty path",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "health",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "path without leading slash",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "health",
				Path:      "health",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "whitespace path",
			variants: EndpointVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Name:      "health",
				Path:      "  /health",
			},
			wantErr: xerrors.ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewValidated(NewEndpoint(tc.variants))
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.True(t, got.IsValid())
			if len(tc.variants.ExpectedHTTPStatusCodes) == 0 {
				require.Equal(t, []int32{200}, got.Value.ExpectedHTTPStatusCodes())
				return
			}
			require.Equal(t, tc.variants.ExpectedHTTPStatusCodes, got.Value.ExpectedHTTPStatusCodes())
		})
	}
}

func TestEndpointIdentityValidation(t *testing.T) {
	t.Parallel()

	for _, tc := range identityCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := NewEndpoint(validEndpointVariants(), CreatedEndpoint(tc.base))
			got, err := NewValidated(e)
			if tc.wantErr == nil {
				require.NoError(t, err)
				require.True(t, got.IsValid())
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
			require.Nil(t, got)
		})
	}
}

func TestEndpointUpdate(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	e := NewEndpoint(validEndpointVariants(), CreatedEndpoint(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	next := EndpointVariants{
		ServiceID:               uuid.Must(uuid.NewV7()),
		Name:                    "ready",
		Path:                    "/ready",
		Enabled:                 false,
		ExpectedHTTPStatusCodes: []int32{401, 403},
	}
	require.NoError(t, e.Update(next))

	require.Equal(t, next.ServiceID, e.ServiceID())
	require.Equal(t, next.Name, e.Name())
	require.Equal(t, next.Path, e.Path())
	require.Equal(t, next.Enabled, e.Enabled())
	require.Equal(t, next.ExpectedHTTPStatusCodes, e.ExpectedHTTPStatusCodes())
	require.Equal(t, past, e.CreatedAt())
	require.True(t, e.UpdatedAt().After(past))
}

func TestEndpointUpdateInvalidStillMutates(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	e := NewEndpoint(validEndpointVariants(), CreatedEndpoint(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))
	err := e.Update(EndpointVariants{
		ServiceID: e.ServiceID(),
		Name:      "ready",
		Path:      "ready",
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Equal(t, "ready", e.Name())
	require.Equal(t, "ready", e.Path())
	require.Equal(t, past, e.CreatedAt())
	require.True(t, e.UpdatedAt().After(past))
}
