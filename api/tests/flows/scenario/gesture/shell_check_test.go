package gesture_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type shellCheckCase struct {
	name    string
	check   gesture.ShellCheck
	wantErr error
	want    bool
}

func checkShellCheck(
	t *testing.T,
	tc shellCheckCase,
) {
	t.Helper()
	require.ErrorIs(t, tc.check.Validate(), tc.wantErr)
	if tc.wantErr == nil {
		require.Equal(t, tc.want, tc.check.Expected())
	}
}

func TestShellCheckValidate(t *testing.T) {
	absent := false
	tests := []shellCheckCase{
		{name: "id only", check: gesture.ShellCheck{ID: "tab-1"}, want: true},
		{name: "text and state", check: gesture.ShellCheck{ID: "tab-1", Text: "Chat", State: gesture.StateSelected}, want: true},
		{name: "absent", check: gesture.ShellCheck{ID: "tab-1", Present: &absent}},
		{name: "no id", wantErr: kind.ErrMissingField},
		{name: "a count", check: gesture.ShellCheck{ID: "row", Count: 1}, want: true},
		{name: "a negative count", check: gesture.ShellCheck{ID: "row", Count: -1}, wantErr: gesture.ErrNegativeCount},
		{name: "a deadline", check: gesture.ShellCheck{ID: "tab-1", Deadline: time.Second}, want: true},
		{name: "a negative deadline", check: gesture.ShellCheck{ID: "tab-1", Deadline: -time.Second}, wantErr: gesture.ErrNegativeDeadline},
		{name: "unknown state names the vocabulary", check: gesture.ShellCheck{ID: "x", State: "glowing"}, wantErr: gesture.ErrUnknownState},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkShellCheck(t, tc)
		})
	}
}
