package failure_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
)

type deniedErrorErrorNamesWhatFailedCase struct {
	name string
	err  error
	want string
}

func (tc deniedErrorErrorNamesWhatFailedCase) run(t *testing.T) {
	if got := tc.err.Error(); got != tc.want {
		t.Fatalf("Error() = %q, want %q", got, tc.want)
	}
}

func TestDeniedErrorErrorNamesWhatFailed(t *testing.T) {
	tests := []deniedErrorErrorNamesWhatFailedCase{
		{name: "message", err: failure.DeniedError{Op: "create"}, want: "folder: create: denied"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
