package render_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestGenerate(t *testing.T) {
	output := render.Generate(t, "interface i { f: func(); }\nworld w { import i; }")
	for _, name := range []string{"world_witbind.go", "abi/abi_witbind.go", "i/iface_witbind.go", "i/codec_witbind.go"} {
		render.RequireFragments(t, output, name, []string{"package "})
	}
}
