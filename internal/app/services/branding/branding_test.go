package branding

import (
	"bytes"
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type stubSettingsRepo struct {
	mu        sync.Mutex
	rows      map[string]*entities.Setting
	getErr    error
	saveErr   error
	saveCount int
}

func (s *stubSettingsRepo) Get(_ context.Context, id string) (*entities.Setting, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return nil, s.getErr
	}
	row, ok := s.rows[id]
	if !ok {
		return nil, xerrors.ErrNotFound
	}
	return &entities.Setting{
		ID:        row.ID,
		Data:      append(json.RawMessage(nil), row.Data...),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *stubSettingsRepo) Upsert(_ context.Context, id string, settings json.RawMessage) (*entities.Setting, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return nil, s.saveErr
	}
	if s.rows == nil {
		s.rows = make(map[string]*entities.Setting)
	}
	s.saveCount++
	now := time.Now().UTC()
	row := &entities.Setting{
		ID:        id,
		Data:      append(json.RawMessage(nil), settings...),
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.rows[id] = row
	return row, nil
}

func TestGet_DefaultsWhenMissing(t *testing.T) {
	t.Parallel()

	uc := New(&stubSettingsRepo{})
	result, err := uc.Get(context.Background())
	require.NoError(t, err)
	require.Equal(t, entities.DefaultServiceName, result.ServiceName)
	require.Nil(t, result.LogoURL)
}

func TestUpdateName_PersistsCustomName(t *testing.T) {
	t.Parallel()

	repo := &stubSettingsRepo{}
	uc := New(repo)

	result, err := uc.UpdateName(context.Background(), &command.UpdateBrandingNameCommand{
		ServiceName: "  Acme Ops  ",
	})
	require.NoError(t, err)
	require.Equal(t, "Acme Ops", result.ServiceName)
	require.Equal(t, 1, repo.saveCount)
	require.Contains(t, repo.rows, entities.SettingIDBranding)
}

func TestSetAsset_RejectsNonImage(t *testing.T) {
	t.Parallel()

	uc := New(&stubSettingsRepo{})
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

	uc := New(&stubSettingsRepo{})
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

func TestSetAndClearDarkLogo(t *testing.T) {
	t.Parallel()

	uc := New(&stubSettingsRepo{})
	png := []byte{0x89, 0x50, 0x4e, 0x47}

	saved, err := uc.SetAsset(context.Background(), &command.SetBrandingAssetCommand{
		Kind:        entities.BrandingAssetLogoDark,
		Filename:    "logo-dark.png",
		ContentType: "image/png",
		Size:        int64(len(png)),
		Body:        png,
	})
	require.NoError(t, err)
	require.NotNil(t, saved.LogoDarkURL)
	require.Contains(t, *saved.LogoDarkURL, entities.BrandingLogoDarkURLPath)
	require.Nil(t, saved.LogoURL)

	asset, err := uc.GetAsset(context.Background(), entities.BrandingAssetLogoDark)
	require.NoError(t, err)
	require.True(t, bytes.Equal(png, asset.Data))

	cleared, err := uc.ClearAsset(context.Background(), entities.BrandingAssetLogoDark)
	require.NoError(t, err)
	require.Nil(t, cleared.LogoDarkURL)
}

func TestSetAsset_TooLarge(t *testing.T) {
	t.Parallel()

	uc := New(&stubSettingsRepo{})
	body := bytes.Repeat([]byte{1}, entities.MaxBrandingAssetBytes+1)
	_, err := uc.SetAsset(context.Background(), &command.SetBrandingAssetCommand{
		Kind:        entities.BrandingAssetLogo,
		Filename:    "icon.png",
		ContentType: "image/png",
		Size:        int64(len(body)),
		Body:        body,
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
}
