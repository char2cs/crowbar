package codecfix

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

func RequireEncoded(
	t *testing.T,
	value any,
	want string,
) {
	t.Helper()
	got, err := codec.EncodeJSON(value)
	if err != nil || string(got) != want {
		t.Fatalf("EncodeJSON() = %s, %v; want %s", got, err, want)
	}
}
