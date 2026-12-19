package codec_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestEmit(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "lift and load per type", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatIRec(", "func LoadMemIRec(", "func LiftFlatIShape("}},
		{Name: "list", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatListIRec("}},
		{Name: "option", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatOptIRec("}},
		{Name: "tuple", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatTup2U8String("}},
		{Name: "result", File: "i/codec_witbind.go", Wants: []string{"func StoreMemResUnitOrString("}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
