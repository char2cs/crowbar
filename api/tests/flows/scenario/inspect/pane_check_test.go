package inspect_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestPaneCheckValidate(t *testing.T) {
	expect := map[string]any{"/text": "hi"}
	tests := []struct {
		name    string
		check   inspect.PaneCheck
		wantErr error
	}{
		{name: "read once", check: inspect.PaneCheck{Label: "Chat", Script: "1", Expect: expect}},
		{name: "wait until", check: inspect.PaneCheck{Label: "Chat", Script: "1", Expect: expect, Deadline: time.Second}},
		{name: "no label", check: inspect.PaneCheck{Script: "1", Expect: expect}, wantErr: kind.ErrMissingField},
		{name: "no script", check: inspect.PaneCheck{Label: "Chat", Expect: expect}, wantErr: kind.ErrMissingField},
		{name: "no expect", check: inspect.PaneCheck{Label: "Chat", Script: "1"}, wantErr: inspect.ErrNoPaneExpect},
		{name: "negative deadline", check: inspect.PaneCheck{Label: "Chat", Script: "1", Expect: expect, Deadline: -time.Second}, wantErr: gesture.ErrNegativeDeadline},
		{name: "pointer without slash", check: inspect.PaneCheck{Label: "Chat", Script: "1", Expect: map[string]any{"text": "hi"}}, wantErr: kind.ErrBadPointer},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.check.Validate(), tc.wantErr)
		})
	}
}
