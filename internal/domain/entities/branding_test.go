package entities

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInstanceBranding_DefaultName(t *testing.T) {
	t.Parallel()

	branding := NewInstanceBranding(InstanceBrandingVariants{})
	require.Equal(t, DefaultServiceName, branding.ServiceName())

	validated, err := NewValidated(branding)
	require.NoError(t, err)
	require.True(t, validated.IsValid())
}

func TestInstanceBranding_RejectsLongName(t *testing.T) {
	t.Parallel()

	branding := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: strings.Repeat("a", MaxServiceNameLen+1),
	})
	_, err := NewValidated(branding)
	require.Error(t, err)
}

func TestInstanceBranding_RejectsInvalidAssetType(t *testing.T) {
	t.Parallel()

	branding := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: DefaultServiceName,
		Logo: &BrandingAsset{
			ContentType: "application/pdf",
			Data:        []byte("data"),
		},
	})
	_, err := NewValidated(branding)
	require.Error(t, err)
}

func TestInstanceBranding_AllowsSVGAndICO(t *testing.T) {
	t.Parallel()

	branding := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: "Ops",
		Logo: &BrandingAsset{
			ContentType: "image/svg+xml",
			Data:        []byte("<svg></svg>"),
		},
		Favicon: &BrandingAsset{
			ContentType: "image/x-icon",
			Data:        []byte{0, 0, 1, 0},
		},
	})
	_, err := NewValidated(branding)
	require.NoError(t, err)
}

func TestInstanceBranding_SettingsJSONRoundTrip(t *testing.T) {
	t.Parallel()

	updatedAt := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	original := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: "Acme Ops",
		Logo: &BrandingAsset{
			ContentType: "image/png",
			Data:        []byte{0x89, 0x50, 0x4e, 0x47},
		},
		Favicon: &BrandingAsset{
			ContentType: "image/x-icon",
			Data:        []byte{0, 0, 1, 0},
		},
		UpdatedAt: updatedAt,
	})

	payload, err := original.MarshalSettings()
	require.NoError(t, err)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(payload, &doc))
	require.JSONEq(t, `"Acme Ops"`, string(doc["service_name"]))

	got, err := UnmarshalInstanceBranding(payload, updatedAt)
	require.NoError(t, err)
	require.Equal(t, "Acme Ops", got.ServiceName())
	require.Equal(t, "image/png", got.Logo().ContentType)
	require.Equal(t, []byte{0x89, 0x50, 0x4e, 0x47}, got.Logo().Data)
	require.Equal(t, "image/x-icon", got.Favicon().ContentType)
	require.Equal(t, []byte{0, 0, 1, 0}, got.Favicon().Data)
	require.Equal(t, updatedAt, got.UpdatedAt())
}

func TestUnmarshalInstanceBranding_DefaultsEmptyJSON(t *testing.T) {
	t.Parallel()

	got, err := UnmarshalInstanceBranding(json.RawMessage(`{}`), time.Time{})
	require.NoError(t, err)
	require.Equal(t, DefaultServiceName, got.ServiceName())
	require.True(t, got.Logo().Empty())
	require.True(t, got.Favicon().Empty())
}

func TestUnmarshalInstanceBranding_RejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	_, err := UnmarshalInstanceBranding(json.RawMessage(`{`), time.Time{})
	require.Error(t, err)
}
