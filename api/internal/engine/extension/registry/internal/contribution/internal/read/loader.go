package read

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

type Loader interface {
	Read(
		unpacked unpack.Result,
	) (
		offer Offer,
		declared grant.Ask,
		storage int,
		err error,
	)
}
