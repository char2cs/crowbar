package codec_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

const forwardWit = `
interface shared { record rec { a: u8 } }
interface user { use shared.{rec}; f: func(x: rec) -> rec; }
world w { import shared; import user; }
`

func TestForwardForeignRecord(t *testing.T) {
	output := render.Generate(t, forwardWit)
	render.RequireFragments(t, output, "user/codec_witbind.go", []string{
		"return shared.LiftFlatSharedRec(a, in)",
		"return shared.LoadMemSharedRec(a, ptr)",
		"return shared.LowerFlatSharedRec(a, out, v)",
		"return shared.StoreMemSharedRec(a, ptr, v)",
	})
	render.RequireFragments(t, output, "shared/codec_witbind.go", []string{"func LiftFlatSharedRec(", "func StoreMemSharedRec("})
}
