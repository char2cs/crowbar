package main

import "testing"

func TestGenBranches(t *testing.T) {
	cases := []genFragmentCase{
		{name: "option arms", file: "codec_witbind.go", wants: []string{"func liftFlatOptIRec("}},
		{name: "result arms", file: "codec_witbind.go", wants: []string{"func storeMemResOwnIConnOrString("}},
		{name: "variant arms", file: "codec_witbind.go", wants: []string{"case 2:\n\t\tp, err := liftFlatIRec(a, in)"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
