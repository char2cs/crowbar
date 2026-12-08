package bundle

import "context"

type bundledInstaller interface {
	Install(ctx context.Context, path string) (Unpacked, error)
}
