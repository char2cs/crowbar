package host_test

import (
	"testing"
)

func TestEmitExported(t *testing.T) {
	out := generateWit(t, "interface g { run: func(n: u32) -> result<string, string>; }\nworld w { export g; }")
	requireFragments(t, out, "g/iface_witbind.go", []string{"type Exports interface", "func Bind(", "CallRaw"})
	requireFragments(t, out, "world_witbind.go", []string{"type Bindings struct", "func NewBindings(", "Link("})
}
