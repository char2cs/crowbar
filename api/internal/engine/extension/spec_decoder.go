package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

type specDecoder func(manifest []byte) (bundle.UnpackSpec, error)

func (d specDecoder) Decode(
	manifest []byte,
) (
	spec bundle.UnpackSpec,
	err error,
) {
	return d(manifest)
}
