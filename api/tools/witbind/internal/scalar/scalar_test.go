package scalar_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestCodec(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "enum range check", File: "i/codec_witbind.go", Wants: []string{"raw := uint32(in.Next())", "IColor: invalid case"}},
		{Name: "flags bits", File: "i/codec_witbind.go", Wants: []string{"return Perm(in.Next()), nil"}},
		{Name: "primitive", File: "abi/primitive_witbind.go", Wants: []string{"func LiftFlatU8(", "func LoadMemU8("}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
