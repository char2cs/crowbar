package value_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

func TestOwnedKey(t *testing.T) {
	cases := []struct {
		name string
		call invocation.Call
		want string
	}{
		{name: "the owned folder wins", call: invocation.Call{FolderKey: "user", OwnedFolder: "owned"}, want: "owned"},
		{name: "the folder key without an owned folder", call: invocation.Call{FolderKey: "user"}, want: "user"},
		{name: "neither key", call: invocation.Call{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := value.OwnedKey(tc.call); got != tc.want {
				t.Fatalf("OwnedKey = %q, want %q", got, tc.want)
			}
		})
	}
}
