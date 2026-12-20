package value_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/value"
)

type decodeValuesCase struct {
	name    string
	raw     string
	want    value.DiscardValues
	wantErr bool
}

func (tc decodeValuesCase) run(t *testing.T) {
	got, err := value.DecodeValues[value.DiscardValues](tc.raw)
	if (err != nil) != tc.wantErr || got != tc.want {
		t.Fatalf("DecodeValues = %+v, %v", got, err)
	}
}

func TestDecodeValues(t *testing.T) {
	tests := []decodeValuesCase{
		{name: "empty", raw: ""},
		{name: "values", raw: `{"dropBranch":true}`, want: value.DiscardValues{DropBranch: true}},
		{name: "malformed", raw: `{`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestEncodeValue(t *testing.T) {
	got, err := value.EncodeValue(value.DiscardValues{DropBranch: true})
	if err != nil || got != `{"dropBranch":true}` {
		t.Fatalf("EncodeValue = %q, %v", got, err)
	}
}
