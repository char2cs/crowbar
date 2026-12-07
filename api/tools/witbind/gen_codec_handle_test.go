package main

import "testing"

func TestGenCodecHandle(t *testing.T) {
	cases := []genFragmentCase{
		{name: "borrow resolves the registered object", file: "codec_witbind.go", wants: []string{"func resolveBorrowIConn(", "func liftFlatBorrowIConn("}},
		{name: "own is lowered", file: "codec_witbind.go", wants: []string{"OwnIConn"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
