package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

type Reader interface {
	Read(
		unpacked unpack.Result,
	) (
		offer Offer,
		declared grant.Ask,
		storage int,
		err error,
	)
}

func NewReader(
	packages Package,
) Reader {
	return read.NewLoader(packages)
}
