package logstatus_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func replaceAll(
	t *testing.T,
	statuses logstatus.Book,
	steps [][]logstatus.Line,
) {
	t.Helper()
	for _, lines := range steps {
		require.NoError(t, statuses.Replace(context.Background(), "git", lines))
	}
}

func replaceAllFacts(
	t *testing.T,
	statuses logstatus.Book,
	steps []logstatus.Facts,
) {
	t.Helper()
	for _, facts := range steps {
		require.NoError(t, statuses.ReplaceFacts(context.Background(), "git", facts))
	}
}

func TestLogStatusesReplace(t *testing.T) {
	one := []logstatus.Line{{Text: "Not signed in"}}
	two := []logstatus.Line{{Text: "Ready"}, {Text: "gh found"}}
	tests := []struct {
		name  string
		steps [][]logstatus.Line
		want  []logstatus.Line
	}{
		{name: "nothing yet", want: nil},
		{name: "the lines are kept", steps: [][]logstatus.Line{one}, want: one},
		{name: "a later set replaces the earlier", steps: [][]logstatus.Line{one, two}, want: two},
		{name: "an empty set clears", steps: [][]logstatus.Line{one, nil}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statuses := logstatus.New(&signals{})
			replaceAll(t, statuses, tt.steps)

			require.Equal(t, tt.want, statuses.Lines("git"))
		})
	}
}

func TestLogStatusesKeepOwnersApartAndCopyTheirInput(t *testing.T) {
	statuses := logstatus.New(&signals{})
	lines := []logstatus.Line{{Text: "a"}}
	require.NoError(t, statuses.Replace(context.Background(), extension.ID("git"), lines))
	lines[0].Text = "changed"

	require.Equal(t, []logstatus.Line{{Text: "a"}}, statuses.Lines("git"))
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
	one := []logstatus.Line{{Text: "a"}}
	tests := []struct {
		name  string
		steps [][]logstatus.Line
		want  int
	}{
		{name: "new lines", steps: [][]logstatus.Line{one}, want: 1},
		{name: "the same lines again", steps: [][]logstatus.Line{one, one}, want: 1},
		{name: "another tone", steps: [][]logstatus.Line{one, {{Tone: wittypes.ToneWarning, Text: "a"}}}, want: 2},
		{name: "cleared", steps: [][]logstatus.Line{one, nil}, want: 2},
		{name: "clearing nothing", steps: [][]logstatus.Line{nil, {}}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := &signals{}

			replaceAll(t, logstatus.New(sent), tt.steps)

			require.Len(t, sent.sent, tt.want)
			requireChanged(t, sent.sent)
		})
	}
}

func TestLogStatusesKeepFactsAndSignalOnlyAChange(t *testing.T) {
	one := logstatus.Facts{Title: "Programs", Rows: []logstatus.Fact{{Label: "Git", Value: "2"}}}
	renamed := logstatus.Facts{Title: "Tools", Rows: one.Rows}
	noted := logstatus.Facts{Title: "Programs", Rows: []logstatus.Fact{{Label: "Git", Value: "2", Note: "n"}}}
	tests := []struct {
		name  string
		steps []logstatus.Facts
		want  logstatus.Facts
		sent  int
	}{
		{name: "nothing yet"},
		{name: "new facts", steps: []logstatus.Facts{one}, want: one, sent: 1},
		{name: "the same facts again", steps: []logstatus.Facts{one, one}, want: one, sent: 1},
		{name: "another title", steps: []logstatus.Facts{one, renamed}, want: renamed, sent: 2},
		{name: "another note", steps: []logstatus.Facts{one, noted}, want: noted, sent: 2},
		{name: "cleared", steps: []logstatus.Facts{one, {}}, sent: 2},
		{name: "clearing nothing", steps: []logstatus.Facts{{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := &signals{}
			statuses := logstatus.New(sent)

			replaceAllFacts(t, statuses, tt.steps)

			require.Equal(t, tt.want, statuses.Facts("git"))
			require.Zero(t, statuses.Facts("deploy"))
			require.Len(t, sent.sent, tt.sent)
			requireChanged(t, sent.sent)
		})
	}
}

func TestLogStatusesCopyTheFactsTheyKeep(t *testing.T) {
	statuses := logstatus.New(&signals{})
	rows := []logstatus.Fact{{Label: "Git"}}
	require.NoError(t, statuses.ReplaceFacts(context.Background(), "git", logstatus.Facts{Rows: rows}))
	rows[0].Label = "changed"

	statuses.Facts("git").Rows[0].Label = "changed"

	require.Equal(t, "Git", statuses.Facts("git").Rows[0].Label)
}

func TestLogStatusesClearEverythingWithOneSignal(t *testing.T) {
	sent := &signals{}
	statuses := logstatus.New(sent)
	require.NoError(t, statuses.Replace(context.Background(), "git", []logstatus.Line{{Text: "a"}}))
	require.NoError(t, statuses.ReplaceFacts(context.Background(), "git", logstatus.Facts{Rows: []logstatus.Fact{{Label: "Git"}}}))
	sent.sent = nil

	require.NoError(t, statuses.Clear(context.Background(), "git"))
	require.NoError(t, statuses.Clear(context.Background(), "git"))

	require.Empty(t, statuses.Lines("git"))
	require.Zero(t, statuses.Facts("git"))
	require.Len(t, sent.sent, 1)
	requireChanged(t, sent.sent)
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
