package sequence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestCodecSeq(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "string", File: "abi/primitive_witbind.go", Wants: []string{"func LiftFlatString(", "func LoadMemString("}},
		{Name: "byte list", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatListU8(", "ReadBytes"}},
		{Name: "record list", File: "i/codec_witbind.go", Wants: []string{"func LoadMemListIRec("}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
