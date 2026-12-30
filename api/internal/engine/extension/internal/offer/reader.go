package offer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Reader interface {
	Of(
		unpacked unpack.Result,
	) (
		offered registry.Offer,
		ask registry.Ask,
		storage int,
		err error,
	)
	Current(
		held *registry.Record,
	) (
		offered registry.Offer,
		err error,
	)
	Staged(
		ctx context.Context,
		id extension.ID,
	) (
		held *registry.Record,
		unpacked unpack.Result,
		err error,
	)
}
