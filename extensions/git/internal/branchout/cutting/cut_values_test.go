package cutting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
)

type decodeCutValuesCase struct {
	name    string
	raw     string
	want    string
	wantErr bool
}

func (tc decodeCutValuesCase) run(t *testing.T) {
	got, err := cutting.DecodeCutValues(tc.raw)
	if (err != nil) != tc.wantErr || got.Branch != tc.want {
		t.Fatalf("DecodeCutValues = %+v, %v", got, err)
	}
}

func TestDecodeCutValues(t *testing.T) {
	tests := []decodeCutValuesCase{
		{name: "empty", raw: "", want: ""},
		{name: "branch", raw: `{"branch":"feat"}`, want: "feat"},
		{name: "malformed", raw: `[`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestCutValuesEncodeRoundTrips(t *testing.T) {
	encoded, err := cutting.CutValues{Branch: "feat"}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := cutting.DecodeCutValues(encoded)
	if err != nil || got.Branch != "feat" {
		t.Fatalf("round trip = %+v, %v", got, err)
	}
}
