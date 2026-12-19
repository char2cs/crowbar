package seed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

type Installer interface {
	Install(ctx context.Context, path string) (unpack.Result, error)
}
