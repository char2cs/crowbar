package codec_test

import "testing"

func TestGenCodecSeq(t *testing.T) {
	cases := []genFragmentCase{
		{name: "string", file: "codec_witbind.go", wants: []string{"func liftFlatString(", "func loadMemString("}},
		{name: "byte list", file: "codec_witbind.go", wants: []string{"func liftFlatListU8(", "readBytes"}},
		{name: "record list", file: "codec_witbind.go", wants: []string{"func loadMemListIRec("}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
