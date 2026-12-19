package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

var _ contract.LogStatus = (*contract.LogStatuses)(nil)

func replaceAll(
	t *testing.T,
	statuses *contract.LogStatuses,
	steps [][]contract.LogStatusLine,
) {
	t.Helper()
	for _, lines := range steps {
		require.NoError(t, statuses.Replace(context.Background(), "git", lines))
	}
}

func TestLogStatusesReplace(t *testing.T) {
	one := []contract.LogStatusLine{{Text: "Not signed in"}}
	two := []contract.LogStatusLine{{Text: "Ready"}, {Text: "gh found"}}
	tests := []struct {
		name  string
		steps [][]contract.LogStatusLine
		want  []contract.LogStatusLine
	}{
		{name: "nothing yet", want: nil},
		{name: "the lines are kept", steps: [][]contract.LogStatusLine{one}, want: one},
		{name: "a later set replaces the earlier", steps: [][]contract.LogStatusLine{one, two}, want: two},
		{name: "an empty set clears", steps: [][]contract.LogStatusLine{one, nil}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statuses := contract.NewLogStatuses()
			replaceAll(t, statuses, tt.steps)

			require.Equal(t, tt.want, statuses.Lines("git"))
		})
	}
}

func TestLogStatusesKeepOwnersApartAndCopyTheirInput(t *testing.T) {
	statuses := contract.NewLogStatuses()
	lines := []contract.LogStatusLine{{Text: "a"}}
	require.NoError(t, statuses.Replace(context.Background(), extension.ID("git"), lines))
	lines[0].Text = "changed"

	require.Equal(t, []contract.LogStatusLine{{Text: "a"}}, statuses.Lines("git"))
	require.Empty(t, statuses.Lines("deploy"))
}
