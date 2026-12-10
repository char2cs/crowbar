package offer

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"

type Specs func(data []byte) (bundle.UnpackSpec, error)

func (s Specs) Decode(
	data []byte,
) (
	bundle.UnpackSpec,
	error,
) {
	return s(data)
}
