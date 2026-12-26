package double

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

func RequireEveryError(
	tb testing.TB,
	err error,
	wants []error,
) {
	tb.Helper()
	if len(wants) == 0 && err != nil {
		tb.Fatalf("unexpected error: %v", err)
	}
	for _, want := range wants {
		if !errors.Is(err, want) {
			tb.Fatalf("error %v is not %v", err, want)
		}
	}
}

func NoArgs(
	scene.World,
) map[string]any {
	return nil
}

func FixedDir() (
	string,
	error,
) {
	return "/tmp/dir", nil
}
