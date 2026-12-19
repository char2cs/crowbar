package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestCodec(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "record fields in order", File: "i/codec_witbind.go", Wants: []string{"v.A, err = abi.LiftFlatU8(a, in)", "v.B, err = abi.LiftFlatString(a, in)"}},
		{Name: "record memory offsets", File: "i/codec_witbind.go", Wants: []string{"abi.LoadMemU8(a, ptr+0)", "abi.LoadMemString(a, ptr+4)"}},
		{Name: "tuple", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatTup2U8String("}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
