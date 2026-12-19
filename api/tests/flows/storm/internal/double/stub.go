package double

import (
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

func RequireEveryError(
	t Reporter,
	err error,
	wants []error,
) {
	t.Helper()
	if len(wants) == 0 && err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range wants {
		if !errors.Is(err, want) {
			t.Fatalf("error %v is not %v", err, want)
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
