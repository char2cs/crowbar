package variant_test

import (
	"testing"
)

func TestCodec(t *testing.T) {
	cases := []fragmentCase{
		{Name: "discriminant", File: "i/codec_witbind.go", Wants: []string{"disc := uint32(in.Next())", "IShape: invalid case"}},
		{Name: "primitive payload case", File: "i/codec_witbind.go", Wants: []string{"ShapeCircle{Value: p}"}},
		{Name: "record payload case", File: "i/codec_witbind.go", Wants: []string{"ShapeNamed{Value: p}"}},
		{Name: "memory form", File: "i/codec_witbind.go", Wants: []string{"func LoadMemIShape("}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
