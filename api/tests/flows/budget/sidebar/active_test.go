package sidebar

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func gitAnswer(
	status string,
	decorated string,
) func(binding.Request) string {
	return func(
		request binding.Request,
	) string {
		switch request.Path {
		case gitStatusPath:
			return status
		case "/v1/spaces/s1/tree":
			return rowsOf(activeRows, "")
		}
		return decorated
	}
}

func TestGitActive(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		want    int64
		wantErr error
	}{
		{name: "measures the live instance", status: `{"instances":1,"memoryBytes":4096}`, want: 4096},
		{name: "no live instance", status: `{"instances":0,"memoryBytes":4096}`, wantErr: errNotActive},
		{name: "no memory reported", status: `{"instances":1}`, wantErr: errNotActive},
		{name: "a crashed instance", status: `{"instances":1,"memoryBytes":1,"crashes":1}`, wantErr: errNotActive},
		{name: "an exceeded limit", status: `{"instances":1,"memoryBytes":1,"lastLimit":"memory"}`, wantErr: errNotActive},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			trees := []worktree{checkout(t, "a"), checkout(t, "b")}
			open := &fakeSession{answer: gitAnswer(tc.status, subtitles(oneLine, "a", "b"))}
			verdict, err := gitActive(context.Background(), sidebar{open: open, where: sessionTarget(), trees: trees})
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, verdict.Observed)
		})
	}
}

func TestGitActiveWaitsForEveryWorktree(t *testing.T) {
	trees := []worktree{checkout(t, "a"), checkout(t, "b")}
	ctx, cancel := context.WithCancel(context.Background())
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		if request.Path != gitStatusPath {
			cancel()
		}
		return gitAnswer(`{}`, subtitles(oneLine, "a"))(request)
	}}
	_, err := gitActive(ctx, sidebar{open: open, where: sessionTarget(), trees: trees})
	require.ErrorIs(t, err, context.Canceled)
}

func TestGitAtRestWaitsUntilNoInstanceIsLive(t *testing.T) {
	calls := 0
	open := &fakeSession{answer: func(binding.Request) string {
		calls++
		if calls < 3 {
			return `{"instances":1,"memoryBytes":4096}`
		}
		return `{"instances":0}`
	}}
	require.NoError(t, gitAtRest(context.Background(), sidebar{open: open}))
	require.Equal(t, 3, calls)
}

func TestGitAtRestFailsWhileAnInstanceStaysLive(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	open := &fakeSession{answer: func(binding.Request) string {
		cancel()
		return `{"instances":1}`
	}}
	require.ErrorIs(t, gitAtRest(ctx, sidebar{open: open}), context.Canceled)
}

func TestHighestKeepsThePeak(t *testing.T) {
	peak := highest(gitStatus{Instances: 2, Memory: 5}, gitStatus{Instances: 1, Memory: 9})
	require.Equal(t, gitStatus{Instances: 2, Memory: 9}, peak)
}

func TestGitActiveNeedsTheRowsTheBudgetNames(t *testing.T) {
	open := &fakeSession{answer: func(binding.Request) string { return rowsOf(1, "") }}
	_, err := gitActive(context.Background(), sidebar{open: open, where: sessionTarget()})
	require.ErrorIs(t, err, errShortSidebar)
}

func TestGitTroubleNamesTheStatus(t *testing.T) {
	open := &fakeSession{answer: func(binding.Request) string { return `{"crashes":1}` }}
	err := gitTrouble(context.Background(), open)
	require.ErrorIs(t, err, errNotActive)
	require.ErrorContains(t, err, "Crashes:1")
}

func TestGitActiveJudgesTheLargerOfInstanceAndEngineGrowth(t *testing.T) {
	trees := []worktree{checkout(t, "a")}
	open := &fakeSession{resident: 9000, answer: gitAnswer(`{"instances":1,"memoryBytes":4096}`, subtitles(oneLine, "a"))}
	verdict, err := gitActive(context.Background(), sidebar{open: open, where: sessionTarget(), trees: trees, baseline: 1000})
	require.NoError(t, err)
	require.Equal(t, int64(8000), verdict.Observed)
}
