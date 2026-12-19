package registry

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func Decode(
	data []byte,
) (
	unpack.Spec,
	error,
) {
	return contribution.Decode(data)
}
