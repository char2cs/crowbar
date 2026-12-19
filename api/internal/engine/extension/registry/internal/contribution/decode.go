package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func Decode(
	data []byte,
) (
	unpack.Spec,
	error,
) {
	parsed, err := manifest.Parse(data)
	if err != nil {
		return unpack.Spec{}, err
	}
	return unpack.Spec{ID: parsed.ID, Version: parsed.Version, Wasm: parsed.Wasm, Files: parsed.Files}, nil
}
