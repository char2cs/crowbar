package witbind

import "testing"

func TestGenCodecVariant(t *testing.T) {
	cases := []genFragmentCase{
		{name: "discriminant", file: "codec.go", wants: []string{"disc := uint32(in.next())", "IShape: invalid case"}},
		{name: "primitive payload case", file: "codec.go", wants: []string{"IShapeCircle{Value: p}"}},
		{name: "record payload case", file: "codec.go", wants: []string{"IShapeNamed{Value: p}"}},
		{name: "memory form", file: "codec.go", wants: []string{"func loadMemIShape("}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
