package discard_test

import "testing"

func TestDiscardFailsWhenTheRowsCannotBeListed(t *testing.T) {
	cases := []discardCase{
		{name: "listing", setup: failing("folders.list"), request: request(aKey), wantErr: requireIs(errBoom)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
