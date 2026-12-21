package entities

import (
	"strings"
	"testing"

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
