package host_test

import "testing"

func TestGenEmitExported(t *testing.T) {
	out := generateWit(t, "interface g { run: func(n: u32) -> result<string, string>; }\nworld w { export g; }")
	requireFragments(t, out, "g_witbind.go", []string{"type G interface", "func BindG(", "CallRaw"})
	requireFragments(t, out, "world_witbind.go", []string{"type Bindings struct", "func NewBindings(", "Link("})
}
