package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func Decode(
	data []byte,
) (
	bundle.UnpackSpec,
	error,
) {
	parsed, err := manifest.Parse(data)
	if err != nil {
		return bundle.UnpackSpec{}, err
	}
	return bundle.UnpackSpec{ID: parsed.ID, Version: parsed.Version, Wasm: parsed.Wasm, Files: parsed.Files}, nil
}
