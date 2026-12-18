package loghost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
)

var _ loghost.Status = (*loghost.Statuses)(nil)

func replaceAll(
	t *testing.T,
	statuses *loghost.Statuses,
	steps [][]loghost.StatusLine,
) {
	t.Helper()
	for _, lines := range steps {
		require.NoError(t, statuses.Replace(context.Background(), "git", lines))
	}
}

func TestLogStatusesReplace(t *testing.T) {
	one := []loghost.StatusLine{{Text: "Not signed in"}}
	two := []loghost.StatusLine{{Text: "Ready"}, {Text: "gh found"}}
	tests := []struct {
		name  string
		steps [][]loghost.StatusLine
		want  []loghost.StatusLine
	}{
		{name: "nothing yet", want: nil},
		{name: "the lines are kept", steps: [][]loghost.StatusLine{one}, want: one},
		{name: "a later set replaces the earlier", steps: [][]loghost.StatusLine{one, two}, want: two},
		{name: "an empty set clears", steps: [][]loghost.StatusLine{one, nil}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statuses := loghost.NewStatuses()
			replaceAll(t, statuses, tt.steps)

			require.Equal(t, tt.want, statuses.Lines("git"))
		})
	}
}

func TestLogStatusesKeepOwnersApartAndCopyTheirInput(t *testing.T) {
	statuses := loghost.NewStatuses()
	lines := []loghost.StatusLine{{Text: "a"}}
	require.NoError(t, statuses.Replace(context.Background(), domain.ExtensionID("git"), lines))
	lines[0].Text = "changed"

	require.Equal(t, []loghost.StatusLine{{Text: "a"}}, statuses.Lines("git"))
	require.Empty(t, statuses.Lines("deploy"))
}
