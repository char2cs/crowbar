package scenario_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestPaneCheckValidate(t *testing.T) {
	expect := map[string]any{"/text": "hi"}
	tests := []struct {
		name    string
		check   scenario.PaneCheck
		wantErr error
	}{
		{name: "read once", check: scenario.PaneCheck{Label: "Chat", Script: "1", Expect: expect}},
		{name: "wait until", check: scenario.PaneCheck{Label: "Chat", Script: "1", Expect: expect, Deadline: time.Second}},
		{name: "no label", check: scenario.PaneCheck{Script: "1", Expect: expect}, wantErr: scenario.ErrMissingField},
		{name: "no script", check: scenario.PaneCheck{Label: "Chat", Expect: expect}, wantErr: scenario.ErrMissingField},
		{name: "no expect", check: scenario.PaneCheck{Label: "Chat", Script: "1"}, wantErr: scenario.ErrNoPaneExpect},
		{name: "negative deadline", check: scenario.PaneCheck{Label: "Chat", Script: "1", Expect: expect, Deadline: -time.Second}, wantErr: scenario.ErrNegativeDeadline},
		{name: "pointer without slash", check: scenario.PaneCheck{Label: "Chat", Script: "1", Expect: map[string]any{"text": "hi"}}, wantErr: scenario.ErrBadPointer},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.check.Validate(), tc.wantErr)
		})
	}
}
