package dialog_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/dialog"
)

type decodeFormCase struct {
	name    string
	raw     string
	want    dialog.Form
	wantErr bool
}

func (tc decodeFormCase) run(t *testing.T) {
	got, err := dialog.DecodeForm(tc.raw)
	if (err != nil) != tc.wantErr || got != tc.want {
		t.Fatalf("DecodeForm = %+v, %v", got, err)
	}
}

func TestDecodeForm(t *testing.T) {
	tests := []decodeFormCase{
		{name: "nothing chosen", raw: `{}`},
		{name: "a name with spaces around it", raw: `{"name":" feat "}`, want: dialog.Form{Name: "feat"}},
		{name: "a repository", raw: `{"name":"","repository":"repo:/app"}`, want: dialog.Form{Repository: "repo:/app"}},
		{name: "malformed", raw: `[`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
