package variant_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestBranches(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "option arms", File: "i/codec_witbind.go", Wants: []string{"func LiftFlatOptIRec("}},
		{Name: "result arms", File: "i/codec_witbind.go", Wants: []string{"func StoreMemResOwnIConnOrString("}},
		{Name: "variant arms", File: "i/codec_witbind.go", Wants: []string{"case 2:\n\t\tp, err := LiftFlatIRec(a, in)"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
