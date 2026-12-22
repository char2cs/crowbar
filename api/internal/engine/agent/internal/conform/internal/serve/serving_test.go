package serve_test

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform/internal/serve"
)

const serveWindow = 200 * time.Millisecond

func TestServing_OpenServeRefusesAServerThatNeverHandshakes(t *testing.T) {
	serving := serve.NewServing(shippedDescriptor(t, "codex"))
	command := exec.CommandContext(t.Context(), "cat")
	ctx, cancel := context.WithTimeout(t.Context(), serveWindow)
	defer cancel()

	conn, err := serving.OpenServe(ctx, command)

	require.Error(t, err)
	require.Nil(t, conn)
	require.NoError(t, command.Process.Kill())
}

func TestServing_OpenServeRefusesACommandThatCannotStart(t *testing.T) {
	serving := serve.NewServing(shippedDescriptor(t, "codex"))

	_, err := serving.OpenServe(t.Context(), exec.CommandContext(t.Context(), "/no/such/binary"))

	require.Error(t, err)
}

func TestServing_OpenEndpointRefusesAProviderThatIsNotDialed(t *testing.T) {
	serving := serve.NewServing(shippedDescriptor(t, claude))

	_, err := serving.OpenEndpoint(t.Context(), template.Values{Cwd: t.TempDir(), Tmp: t.TempDir()})

	require.Error(t, err)
}
