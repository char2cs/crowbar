package loghost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
)

var _ loghost.LogStatus = (*loghost.LogStatuses)(nil)

func replaceAll(
	t *testing.T,
	statuses *loghost.LogStatuses,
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
			statuses := loghost.NewLogStatuses()
			replaceAll(t, statuses, tt.steps)

			require.Equal(t, tt.want, statuses.Lines("git"))
		})
	}
}

func TestLogStatusesKeepOwnersApartAndCopyTheirInput(t *testing.T) {
	statuses := loghost.NewLogStatuses()
	lines := []loghost.LogStatusLine{{Text: "a"}}
	require.NoError(t, statuses.Replace(context.Background(), extension.ID("git"), lines))
	lines[0].Text = "changed"

	require.Equal(t, []loghost.LogStatusLine{{Text: "a"}}, statuses.Lines("git"))
	require.Empty(t, statuses.Lines("deploy"))
}
