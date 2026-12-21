package agent_test

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const serveWindow = 200 * time.Millisecond

func TestConformServing_OpenServeRefusesAServerThatNeverHandshakes(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, "codex"))
	require.NoError(t, err)
	command := exec.CommandContext(t.Context(), "cat")
	ctx, cancel := context.WithTimeout(t.Context(), serveWindow)
	defer cancel()

	conn, err := runtime.Serving.OpenServe(ctx, command)

	require.Error(t, err)
	require.Nil(t, conn)
	require.NoError(t, command.Process.Kill())
}

func TestConformServing_OpenServeRefusesACommandThatCannotStart(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, "codex"))
	require.NoError(t, err)

	_, err = runtime.Serving.OpenServe(t.Context(), exec.CommandContext(t.Context(), "/no/such/binary"))

	require.Error(t, err)
}

func TestConformServing_OpenEndpointRefusesAProviderThatIsNotDialed(t *testing.T) {
	runtime, err := agent.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))
	require.NoError(t, err)

	_, err = runtime.Serving.OpenEndpoint(t.Context(), template.Values{Cwd: t.TempDir(), Tmp: t.TempDir()})

	require.Error(t, err)
}
