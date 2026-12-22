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

	svg := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: "Ops",
		Logo: &BrandingAsset{
			ContentType: "image/svg+xml",
			Data:        []byte("<svg></svg>"),
		},
	})
	_, err := NewValidated(svg)
	require.NoError(t, err)

	ico := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: "Ops",
		Logo: &BrandingAsset{
			ContentType: "image/x-icon",
			Data:        []byte{0, 0, 1, 0},
		},
	})
	_, err = NewValidated(ico)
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
	require.True(t, got.LogoDark().Empty())
	require.Equal(t, updatedAt, got.UpdatedAt())
}

func TestInstanceBranding_DarkLogoRoundTrip(t *testing.T) {
	t.Parallel()

	updatedAt := time.Date(2026, 12, 21, 17, 0, 0, 0, time.UTC)
	original := NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: "Acme Ops",
		Logo: &BrandingAsset{
			ContentType: "image/png",
			Data:        []byte{0x89, 0x50, 0x4e, 0x47},
		},
		LogoDark: &BrandingAsset{
			ContentType: "image/svg+xml",
			Data:        []byte("<svg></svg>"),
		},
		UpdatedAt: updatedAt,
	})

	payload, err := original.MarshalSettings()
	require.NoError(t, err)

	got, err := UnmarshalInstanceBranding(payload, updatedAt)
	require.NoError(t, err)
	require.Equal(t, "image/svg+xml", got.LogoDark().ContentType)
	require.Equal(t, []byte("<svg></svg>"), got.LogoDark().Data)
}

func TestUnmarshalInstanceBranding_DefaultsEmptyJSON(t *testing.T) {
	t.Parallel()

	got, err := UnmarshalInstanceBranding(json.RawMessage(`{}`), time.Time{})
	require.NoError(t, err)
	require.Equal(t, DefaultServiceName, got.ServiceName())
	require.True(t, got.Logo().Empty())
}

func TestUnmarshalInstanceBranding_IgnoresLegacyFavicon(t *testing.T) {
	t.Parallel()

	got, err := UnmarshalInstanceBranding(json.RawMessage(`{
		"service_name": "Acme Ops",
		"favicon": {"content_type": "image/x-icon", "data": "AAA="}
	}`), time.Time{})
	require.NoError(t, err)
	require.Equal(t, "Acme Ops", got.ServiceName())
	require.True(t, got.Logo().Empty())
}

func TestUnmarshalInstanceBranding_RejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	_, err := UnmarshalInstanceBranding(json.RawMessage(`{`), time.Time{})
	require.Error(t, err)
}
