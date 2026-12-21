package branding

import (
	"bytes"
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type stubBrandingRepo struct {
	mu        sync.Mutex
	branding  *entities.InstanceBranding
	getErr    error
	saveErr   error
	saveCount int
}

func (s *stubBrandingRepo) Get(context.Context) (*entities.InstanceBranding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.branding == nil {
		return nil, xerrors.ErrNotFound
	}
	return entities.NewInstanceBranding(entities.InstanceBrandingVariants{
		ServiceName: s.branding.ServiceName(),
		Logo:        s.branding.Logo(),
		Favicon:     s.branding.Favicon(),
		UpdatedAt:   s.branding.UpdatedAt(),
	}), nil
}

func (s *stubBrandingRepo) Save(_ context.Context, branding entities.ValidatedInstanceBranding) (*entities.InstanceBranding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return nil, s.saveErr
	}
	s.saveCount++
	value := branding.Value
	s.branding = entities.NewInstanceBranding(entities.InstanceBrandingVariants{
		ServiceName: value.ServiceName(),
		Logo:        value.Logo(),
		Favicon:     value.Favicon(),
		UpdatedAt:   value.UpdatedAt(),
	})
	return s.branding, nil
}

func TestGet_DefaultsWhenMissing(t *testing.T) {
	t.Parallel()

	uc := New(&stubBrandingRepo{})
	result, err := uc.Get(context.Background())
	require.NoError(t, err)
	require.Equal(t, entities.DefaultServiceName, result.ServiceName)
	require.Nil(t, result.LogoURL)
	require.Nil(t, result.FaviconURL)
}

func TestUpdateName_PersistsCustomName(t *testing.T) {
	t.Parallel()

	repo := &stubBrandingRepo{}
	uc := New(repo)

	result, err := uc.UpdateName(context.Background(), &command.UpdateBrandingNameCommand{
		ServiceName: "  Acme Ops  ",
	})
	require.NoError(t, err)
	require.Equal(t, "Acme Ops", result.ServiceName)
	require.Equal(t, 1, repo.saveCount)
}

func TestSetAsset_RejectsNonImage(t *testing.T) {
	t.Parallel()

	uc := New(&stubBrandingRepo{})
	_, err := uc.SetAsset(context.Background(), &command.SetBrandingAssetCommand{
		Kind:        entities.BrandingAssetLogo,
		Filename:    "notes.pdf",
		ContentType: "application/pdf",
		Size:        4,
		Body:        []byte("%PDF"),
	})
	require.Error(t, err)
	require.ErrorIs(t, err, xerrors.ErrValidation)
}

func TestSetAndClearLogo(t *testing.T) {
	t.Parallel()

	uc := New(&stubBrandingRepo{})
	png := []byte{0x89, 0x50, 0x4e, 0x47}

	saved, err := uc.SetAsset(context.Background(), &command.SetBrandingAssetCommand{
		Kind:        entities.BrandingAssetLogo,
		Filename:    "logo.png",
		ContentType: "image/png",
		Size:        int64(len(png)),
		Body:        png,
	})
	require.NoError(t, err)
	require.NotNil(t, saved.LogoURL)
	require.Contains(t, *saved.LogoURL, entities.BrandingLogoURLPath)

	asset, err := uc.GetAsset(context.Background(), entities.BrandingAssetLogo)
	require.NoError(t, err)
	require.Equal(t, "image/png", asset.ContentType)
	require.True(t, bytes.Equal(png, asset.Data))

	cleared, err := uc.ClearAsset(context.Background(), entities.BrandingAssetLogo)
	require.NoError(t, err)
	require.Nil(t, cleared.LogoURL)

	_, err = uc.GetAsset(context.Background(), entities.BrandingAssetLogo)
	require.ErrorIs(t, err, xerrors.ErrNotFound)
}

func TestSetAsset_TooLarge(t *testing.T) {
	t.Parallel()

	uc := New(&stubBrandingRepo{})
	body := bytes.Repeat([]byte{1}, entities.MaxBrandingAssetBytes+1)
	_, err := uc.SetAsset(context.Background(), &command.SetBrandingAssetCommand{
		Kind:        entities.BrandingAssetFavicon,
		Filename:    "icon.png",
		ContentType: "image/png",
		Size:        int64(len(body)),
		Body:        body,
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
}
