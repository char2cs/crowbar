package declaration

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

type Decoder func(manifest []byte) (unpack.Spec, error)

func (d Decoder) Decode(
	manifest []byte,
) (
	spec unpack.Spec,
	err error,
) {
	return d(manifest)
}
