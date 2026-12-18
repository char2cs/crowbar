package failure_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
)

func TestNotRepositoryErrorErrorNamesWhatFailed(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "message", err: failure.NotRepositoryError{Dir: "/x"}, want: "folder: /x: not a git repository"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}
