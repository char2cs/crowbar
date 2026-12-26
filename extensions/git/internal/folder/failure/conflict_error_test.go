package failure_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
)

type conflictErrorCase struct {
	name  string
	cause error
	want  string
}

func (tc conflictErrorCase) run(t *testing.T) {
	err := failure.ConflictError{Cause: tc.cause}
	if got := err.Error(); got != tc.want {
		t.Fatalf("Error() = %q, want %q", got, tc.want)
	}
	if !errors.Is(err, tc.cause) {
		t.Fatalf("cause lost in %v", err)
	}
}

func TestConflictErrorNamesAndKeepsItsCause(t *testing.T) {
	tests := []conflictErrorCase{
		{name: "host conflict", cause: errors.New("revision 4"), want: "folder: conflict: revision 4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
