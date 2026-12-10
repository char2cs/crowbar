package registry

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/offer"
)

func Decode(
	data []byte,
) (
	bundle.UnpackSpec,
	error,
) {
	return offer.Decode(data)
}
