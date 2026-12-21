package export_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestEmitExported(t *testing.T) {
	out := render.Generate(t, "interface g { run: func(n: u32) -> result<string, string>; }\nworld w { export g; }")
	render.RequireFragments(t, out, "g/iface_witbind.go", []string{"type Exports interface", "func Bind(", "CallRaw"})
	render.RequireFragments(t, out, "world_witbind.go", []string{"type Bindings struct", "func NewBindings(", "Link("})
}
