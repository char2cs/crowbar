package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

func (u *Unpacker) Wasm(
	id domain.ExtensionID,
) (
	[]byte,
	error,
) {
	data, err := u.Manifest(id)
	if err != nil {
		return nil, err
	}
	spec, err := u.specs.Decode(data)
	if err != nil {
		return nil, err
	}
	return u.File(id, spec.Wasm)
}
