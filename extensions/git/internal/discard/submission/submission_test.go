package submission_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/submission"
)

type decodeValuesCase struct {
	name    string
	raw     string
	want    submission.DiscardValues
	wantErr bool
}

func (tc decodeValuesCase) run(t *testing.T) {
	got, err := submission.DecodeValues[submission.DiscardValues](tc.raw)
	if (err != nil) != tc.wantErr || got != tc.want {
		t.Fatalf("DecodeValues = %+v, %v", got, err)
	}
}

func TestDecodeValues(t *testing.T) {
	tests := []decodeValuesCase{
		{name: "empty", raw: ""},
		{name: "values", raw: `{"dropBranch":true}`, want: submission.DiscardValues{DropBranch: true}},
		{name: "malformed", raw: `{`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestEncodeValue(t *testing.T) {
	got, err := submission.EncodeValue(submission.DiscardValues{DropBranch: true})
	if err != nil || got != `{"dropBranch":true}` {
		t.Fatalf("EncodeValue = %q, %v", got, err)
	}
}
