package owned

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Set interface {
	Wrap(imports wit.Imports) (wrapped wit.Imports)
	Held() (held bool)
	ReleaseAll(ctx context.Context) (err error)
}

func New() (owner Set) {
	return &tracker{live: map[lease.Handle]struct{}{}}
}
