package adoptfix

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func RequireGuestKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}
