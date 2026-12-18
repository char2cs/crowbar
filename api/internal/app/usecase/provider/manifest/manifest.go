package manifest

import "context"

type Manifest interface {
	ManifestFetch(
		ctx context.Context,
	) (
		enabled bool,
		err error,
	)
	EnableManifestFetch(
		ctx context.Context,
	) error
	DisableManifestFetch(
		ctx context.Context,
	) error
}

func New(
	manifest Manifest,
) Manifest {
	return &manifestService{manifest: manifest}
}
