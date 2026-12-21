package failure_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
)

type refusedErrorErrorNamesWhatFailedCase struct {
	name string
	err  error
	want string
}

func (tc refusedErrorErrorNamesWhatFailedCase) run(t *testing.T) {
	if got := tc.err.Error(); got != tc.want {
		t.Fatalf("Error() = %q, want %q", got, tc.want)
	}
}

func TestRefusedErrorErrorNamesWhatFailed(t *testing.T) {
	tests := []refusedErrorErrorNamesWhatFailedCase{
		{name: "message", err: failure.RefusedError{Reason: "busy"}, want: "folder: refused: busy"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
