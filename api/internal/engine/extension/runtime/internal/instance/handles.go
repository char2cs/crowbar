package instance

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type handles interface {
	Wrap(imports wit.Imports) (wrapped wit.Imports)
	Held() (held bool)
	ReleaseAll(ctx context.Context) (err error)
}
