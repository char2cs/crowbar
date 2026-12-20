package codec_test

import "testing"

func TestGenCodecScalar(t *testing.T) {
	cases := []genFragmentCase{
		{name: "enum range check", file: "codec_witbind.go", wants: []string{"raw := uint32(in.next())", "IColor: invalid case"}},
		{name: "flags bits", file: "codec_witbind.go", wants: []string{"return IPerm(in.next()), nil"}},
		{name: "primitive", file: "codec_witbind.go", wants: []string{"func liftFlatU8(", "func loadMemU8("}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
