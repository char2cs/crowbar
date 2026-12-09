package scenario_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type shellCheckCase struct {
	name    string
	check   scenario.ShellCheck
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
		{name: "id only", check: scenario.ShellCheck{ID: "tab-1"}, want: true},
		{name: "text and state", check: scenario.ShellCheck{ID: "tab-1", Text: "Chat", State: scenario.StateSelected}, want: true},
		{name: "absent", check: scenario.ShellCheck{ID: "tab-1", Present: &absent}},
		{name: "no id", wantErr: scenario.ErrMissingField},
		{name: "a deadline", check: scenario.ShellCheck{ID: "tab-1", Deadline: time.Second}, want: true},
		{name: "a negative deadline", check: scenario.ShellCheck{ID: "tab-1", Deadline: -time.Second}, wantErr: scenario.ErrNegativeDeadline},
		{name: "unknown state names the vocabulary", check: scenario.ShellCheck{ID: "x", State: "glowing"}, wantErr: scenario.ErrUnknownState},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkShellCheck(t, tc)
		})
	}
}
