package codec_test

import "testing"

func TestGenCodecRecord(t *testing.T) {
	cases := []genFragmentCase{
		{name: "record fields in order", file: "codec_witbind.go", wants: []string{"v.A, err = liftFlatU8(a, in)", "v.B, err = liftFlatString(a, in)"}},
		{name: "record memory offsets", file: "codec_witbind.go", wants: []string{"loadMemU8(a, ptr+0)", "loadMemString(a, ptr+4)"}},
		{name: "tuple", file: "codec_witbind.go", wants: []string{"func liftFlatTup2U8String("}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
