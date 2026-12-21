package render_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestFragmentCaseChecksKitchenSink(t *testing.T) {
	render.FragmentCase{Name: "types", File: "i/iface_witbind.go", Wants: []string{"type Rec struct"}}.Check(t)
}
