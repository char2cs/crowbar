package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/offer"

type Reader = offer.Reader

func NewReader(
	packages Package,
) *Reader {
	return offer.NewReader(packages)
}
