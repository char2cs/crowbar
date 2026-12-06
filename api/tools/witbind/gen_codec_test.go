package witbind

import "testing"

func TestGenEmitCodecs(t *testing.T) {
	cases := []genFragmentCase{
		{name: "lift and load per type", file: "codec.go", wants: []string{"func liftFlatIRec(", "func loadMemIRec(", "func liftFlatIShape("}},
		{name: "list", file: "codec.go", wants: []string{"func liftFlatListIRec("}},
		{name: "option", file: "codec.go", wants: []string{"func liftFlatOptIRec("}},
		{name: "tuple", file: "codec.go", wants: []string{"func liftFlatTup2U8String("}},
		{name: "result", file: "codec.go", wants: []string{"func storeMemResUnitOrString("}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
