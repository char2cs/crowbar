package rename_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/rename"
)

func TestDecodeName(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "blank", raw: "  ", want: ""},
		{name: "trimmed name", raw: `{"name":"  feat "}`, want: "feat"},
		{name: "malformed", raw: `{`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rename.DecodeName(tc.raw)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("DecodeName = %q, %v", got, err)
			}
		})
	}
}
