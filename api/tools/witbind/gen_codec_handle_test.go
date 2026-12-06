package witbind

import "testing"

func TestGenCodecHandle(t *testing.T) {
	cases := []genFragmentCase{
		{name: "borrow resolves the registered object", file: "codec.go", wants: []string{"func resolveBorrowIConn(", "func liftFlatBorrowIConn("}},
		{name: "own is lowered", file: "codec.go", wants: []string{"OwnIConn"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
