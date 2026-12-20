package value_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

type ownedKeyCase struct {
	name string
	call invocation.Call
	want string
}

func (tc ownedKeyCase) run(t *testing.T) {
	if got := value.OwnedKey(tc.call); got != tc.want {
		t.Fatalf("OwnedKey = %q, want %q", got, tc.want)
	}
}

func TestOwnedKey(t *testing.T) {
	cases := []ownedKeyCase{
		{name: "the owned folder wins", call: invocation.Call{FolderKey: "user", OwnedFolder: "owned"}, want: "owned"},
		{name: "the folder key without an owned folder", call: invocation.Call{FolderKey: "user"}, want: "user"},
		{name: "neither key", call: invocation.Call{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
