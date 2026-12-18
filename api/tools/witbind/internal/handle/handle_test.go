package handle_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestCodec(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "borrow resolves the registered object", File: "i/codec_witbind.go", Wants: []string{"func resolveBorrowIConn(", "func LiftFlatBorrowIConn("}},
		{Name: "own is lowered", File: "i/codec_witbind.go", Wants: []string{"OwnIConn"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
