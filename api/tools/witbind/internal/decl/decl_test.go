package decl_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestEmitTypes(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "record struct", File: "i/iface_witbind.go", Wants: []string{"type Rec struct {\n\tA uint8\n\tB string\n}"}},
		{Name: "variant with primitive payload", File: "i/iface_witbind.go", Wants: []string{"type ShapeCircle struct{ Value uint32 }"}},
		{Name: "enum consts", File: "i/iface_witbind.go", Wants: []string{"type Color uint32", "ColorGreen"}},
		{Name: "flags consts", File: "i/iface_witbind.go", Wants: []string{"PermRead Perm = 1 << iota"}},
		{Name: "resource with drop", File: "i/iface_witbind.go", Wants: []string{"type Conn interface {", "Drop(ctx context.Context) error"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
