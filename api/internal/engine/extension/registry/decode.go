package registry

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func Decode(
	data []byte,
) (
	bundle.UnpackSpec,
	error,
) {
	return contribution.Decode(data)
}
