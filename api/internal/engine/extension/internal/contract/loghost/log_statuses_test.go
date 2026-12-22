package loghost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func replaceAll(
	t *testing.T,
	statuses loghost.LogStatusBook,
	steps [][]loghost.LogStatusLine,
) {
	t.Helper()
	for _, lines := range steps {
		require.NoError(t, statuses.Replace(context.Background(), "git", lines))
	}
}

func TestLogStatusesReplace(t *testing.T) {
	one := []loghost.LogStatusLine{{Text: "Not signed in"}}
	two := []loghost.LogStatusLine{{Text: "Ready"}, {Text: "gh found"}}
	tests := []struct {
		name  string
		steps [][]loghost.LogStatusLine
		want  []loghost.LogStatusLine
	}{
		{name: "nothing yet", want: nil},
		{name: "the lines are kept", steps: [][]loghost.LogStatusLine{one}, want: one},
		{name: "a later set replaces the earlier", steps: [][]loghost.LogStatusLine{one, two}, want: two},
		{name: "an empty set clears", steps: [][]loghost.LogStatusLine{one, nil}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statuses := loghost.NewLogStatuses(&signals{})
			replaceAll(t, statuses, tt.steps)

			require.Equal(t, tt.want, statuses.Lines("git"))
		})
	}
}

func TestLogStatusesKeepOwnersApartAndCopyTheirInput(t *testing.T) {
	statuses := loghost.NewLogStatuses(&signals{})
	lines := []loghost.LogStatusLine{{Text: "a"}}
	require.NoError(t, statuses.Replace(context.Background(), extension.ID("git"), lines))
	lines[0].Text = "changed"

	require.Equal(t, []loghost.LogStatusLine{{Text: "a"}}, statuses.Lines("git"))
	require.Empty(t, statuses.Lines("deploy"))
}

type signals struct {
	sent []event.Signal
}

func (s *signals) Signal(
	signal event.Signal,
) {
	s.sent = append(s.sent, signal)
}

func TestLogStatusesSignalOnlyAChange(t *testing.T) {
	one := []loghost.LogStatusLine{{Text: "a"}}
	tests := []struct {
		name  string
		steps [][]loghost.LogStatusLine
		want  int
	}{
		{name: "new lines", steps: [][]loghost.LogStatusLine{one}, want: 1},
		{name: "the same lines again", steps: [][]loghost.LogStatusLine{one, one}, want: 1},
		{name: "another tone", steps: [][]loghost.LogStatusLine{one, {{Tone: wittypes.ToneWarning, Text: "a"}}}, want: 2},
		{name: "cleared", steps: [][]loghost.LogStatusLine{one, nil}, want: 2},
		{name: "clearing nothing", steps: [][]loghost.LogStatusLine{nil, {}}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := &signals{}

			replaceAll(t, loghost.NewLogStatuses(sent), tt.steps)

			require.Len(t, sent.sent, tt.want)
			requireChanged(t, sent.sent)
		})
	}
}

func requireChanged(
	t *testing.T,
	sent []event.Signal,
) {
	t.Helper()
	for _, signal := range sent {
		require.Equal(t, event.Signal{Name: event.ExtensionChanged, Target: "git"}, signal)
	}
}
