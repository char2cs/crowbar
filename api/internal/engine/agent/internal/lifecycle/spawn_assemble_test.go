package lifecycle_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	modelproblem "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const refusingProviderEnv = "CROWBAR_LIFECYCLE_REFUSING_PROVIDER"

func TestMain(m *testing.M) {
	if os.Getenv(refusingProviderEnv) != "" {
		serveRefusingProvider()
		return
	}
	os.Exit(m.Run())
}

func serveRefusingProvider() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(scanner.Bytes(), &req) != nil || len(req.ID) == 0 {
			continue
		}
		reply := map[string]any{"id": req.ID, "result": map[string]string{}}
		if req.Method == "thread/resume" {
			reply = map[string]any{
				"id":    req.ID,
				"error": map[string]any{"code": -32600, "message": "no rollout found for thread id t-dead"},
			}
		}
		line, _ := json.Marshal(reply)
		_, _ = fmt.Fprintln(os.Stdout, string(line))
	}
}

type selfBinPath struct{}

func (selfBinPath) Resolve(
	_ string,
) string {
	return os.Args[0]
}

func (h *spawnHarness) serveBin() port.BinPath {
	if h.apiTransport {
		return selfBinPath{}
	}
	return fakeBinPath{}
}

func TestSpawnAssembleRunRefusesAResumeTheProviderLost(t *testing.T) {
	t.Setenv(refusingProviderEnv, "1")
	h := newSpawnHarness(t)
	h.apiTransport = true
	h.wire(t)
	input := lifecycle.SpawnInput{Launch: &lifecycle.SpawnLaunch{ResumeID: "t-dead"}}
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", input)
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.ErrorIs(t, err, lifecycle.ErrSpawnSessionRefused)
	require.ErrorIs(t, err, protocol.ErrApidriverSessionLost)
	require.Equal(t, modelproblem.SessionLost, problem.Of(err).Code)
}

func TestSpawnAssembleRun(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{PromptMessage: "hi"})
	require.NoError(t, err)
	assembled, err := h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.NotNil(t, assembled.Plan)
	require.Equal(t, "gpt", assembled.Selection.Model)
	require.Empty(t, assembled.AttachArgv)
	require.Contains(t, h.injection.recorded, "r1")
	view, ok := h.live.View("t1")
	require.True(t, ok)
	require.Equal(t, "r1", view.Runner.ID)
}

func TestSpawnAssembleRunRefusesASecondLiveRunner(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{})
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.Error(t, err)
	require.NotEmpty(t, h.dirs.reaped)
}

func TestSpawnAssembleRunWarnsWhenAMovedChatNarrowsItsLevel(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{MoveNote: "moved"})
	require.NoError(t, err)
	_, err = h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Contains(t, h.injection.recorded["r1"], "moved")
}
