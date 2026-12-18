package layout_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
)

func assertSnake(
	t *testing.T,
	name string,
	want string,
) {
	t.Helper()
	got := layout.Snake(name)
	if got != want {
		t.Errorf("Snake(%q) = %q want %q", name, got, want)
	}
}

func TestSnake(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "UserStore", want: "user_store"},
		{name: "HTTPServer", want: "http_server"},
		{name: "ParseURL", want: "parse_url"},
		{name: "FS", want: "fs"},
		{name: "Vault", want: "vault"},
		{name: "myType", want: "my_type"},
		{name: "V2Thing", want: "v2_thing"},
		{name: "A", want: "a"},
		{name: "", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertSnake(t, test.name, test.want)
		})
	}
}
