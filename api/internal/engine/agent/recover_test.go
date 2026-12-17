package agent_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
)

func TestRecoverRun_LeavesAPendingThreadWithoutAnOpenCreateAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "pending", got.State)
}

func TestRecoverRun_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover().Run(t.Context()))
	first, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	require.NoError(t, w.agent.Recover().Run(t.Context()))
	second, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)

	assert.Equal(t, first, second)
}

func TestRecoverRun_FailsAPendingThreadWithAnOpenCreateKeepingThePrompt(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.operations.setOpen("t1")

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "failed", got.State)
	assert.Equal(t, "hello", got.Prompt)
	assert.NotEmpty(t, got.Reason)
}

func TestRecoverRun_NeverMintsAThreadOnlyAnOperationNames(t *testing.T) {
	w := newWorld(t)
	w.operations.setOpen("never-minted")

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	_, err := w.agent.Threads().Get(t.Context(), "never-minted")
	require.Error(t, err)
}

func TestRecoverRun_ARepeatAfterAFailureChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.operations.setOpen("t1")
	require.NoError(t, w.agent.Recover().Run(t.Context()))
	first, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	second, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, first, second)
}

func TestRecoverRun_ClearsTheParkedSaveReportOfEveryThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	assert.ElementsMatch(t, []recordedDismiss{
		{kind: "thread.save", thread: "t1"},
		{kind: "thread.save", thread: "t2"},
	}, w.parked.dismisses)
}

func TestRecoverRun_DeletesALeftoverMCPConfigCarryingABearerToken(t *testing.T) {
	w := newWorld(t)
	leftover := filepath.Join(paths.RunnerDir(w.home, "t1", "r1", "claude"), "mcp.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(leftover), 0o700))
	require.NoError(t, os.WriteFile(leftover, []byte(`{"Authorization":"Bearer secret"}`), 0o600))

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	require.NoFileExists(t, leftover)
}

func TestRecoverRun_AppliesAMoveThatWasLeftPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t, "t1")

	require.NoError(t, w.agent.Recover().Run(t.Context()))

	require.Eventually(t, func() bool {
		got, err := w.agent.Threads().Get(t.Context(), "t1")
		return err == nil && got.Cwd == targetDir
	}, 5*time.Second, 10*time.Millisecond)
}
