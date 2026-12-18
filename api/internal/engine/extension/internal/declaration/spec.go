package declaration

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

type Decoder func(manifest []byte) (bundle.UnpackSpec, error)

func (d Decoder) Decode(
	manifest []byte,
) (
	spec bundle.UnpackSpec,
	err error,
) {
	return d(manifest)
}
