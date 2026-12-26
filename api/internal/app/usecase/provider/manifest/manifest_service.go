package manifest

import (
	"context"
	"fmt"
)

type manifestService struct {
	manifest Manifest
}

func (s *manifestService) ManifestFetch(
	ctx context.Context,
) (
	enabled bool,
	err error,
) {
	enabled, err = s.manifest.ManifestFetch(ctx)
	if err != nil {
		return false, fmt.Errorf("provider: manifest fetch: %w", err)
	}
	return enabled, nil
}

func (s *manifestService) EnableManifestFetch(
	ctx context.Context,
) error {
	if err := s.manifest.EnableManifestFetch(ctx); err != nil {
		return fmt.Errorf("provider: enable manifest fetch: %w", err)
	}
	return nil
}

func (s *manifestService) DisableManifestFetch(
	ctx context.Context,
) error {
	if err := s.manifest.DisableManifestFetch(ctx); err != nil {
		return fmt.Errorf("provider: disable manifest fetch: %w", err)
	}
	return nil
}

func New(
	manifest Manifest,
) Manifest {
	return &manifestService{manifest: manifest}
}
