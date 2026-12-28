package assemble_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	modelproblem "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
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

func TestSpawnAssembleRunRefusesAResumeTheProviderLost(t *testing.T) {
	t.Setenv(refusingProviderEnv, "1")
	h := assemble.NewSpawnHarness(t)
	h.ApiTransport = true
	h.Wire(t)
	input := step.Input{Launch: &delivery.SessionLaunch{ResumeID: "t-dead"}}
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", input)
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.ErrorIs(t, err, supplier.ErrSessionRefused)
	require.ErrorIs(t, err, protocol.ErrApidriverSessionLost)
	require.Equal(t, modelproblem.SessionLost, problem.Of(err).Code)
}

func TestSpawnAssembleRun(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{PromptMessage: "hi"})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.NotNil(t, assembled.Plan)
	require.Equal(t, "gpt", assembled.Selection.Model)
	require.Empty(t, assembled.AttachArgv)
	require.Contains(t, h.Injection.Recorded, "r1")
	view, ok := h.Live.View("t1")
	require.True(t, ok)
	require.Equal(t, "r1", view.Runner.ID)
}

func TestSpawnAssembleRunRefusesASecondLiveRunner(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.Error(t, err)
	require.NotEmpty(t, h.Dirs.Reaped)
}

func TestSpawnAssembleRunRefusesAnAgentRemovedWhileItsChatWasStarting(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)
	h.Providers.RequireErr = descriptor.ErrUnknown

	_, err = h.Assemble.Run(context.Background(), prepared)

	require.ErrorIs(t, err, descriptor.ErrUnknown)
	require.NotEmpty(t, h.Dirs.Reaped)
	used, err := h.Live.AwaitUnused(context.Background(), "codex")
	require.NoError(t, err)
	require.True(t, used)
}

func TestSpawnAssembleRunWarnsWhenAMovedChatNarrowsItsLevel(t *testing.T) {
	h := assemble.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{MoveNote: "moved"})
	require.NoError(t, err)
	_, err = h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Contains(t, h.Injection.Recorded["r1"], "moved")
}
