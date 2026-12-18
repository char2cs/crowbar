package serve

import (
	"bytes"
	"context"
	"os/exec"
	"strconv"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/environment"

	"github.com/stretchr/testify/require"
)

func TestRunServeStopsWhenItsOwnerExits(t *testing.T) {
	owner := exec.CommandContext(context.Background(), "sleep", "600")
	require.NoError(t, owner.Start())
	t.Cleanup(func() { _ = owner.Process.Kill() })
	script := flowskit.ScriptFile(t, textScript)
	out := &lineSink{seen: make(chan struct{})}
	done := make(chan int, 1)
	go func() {
		done <- Run(context.Background(), environment.Environment{
			Args:   []string{"gateway", "run"},
			Lookup: flowskit.Environ{"CROWBAR_FAKE_SCRIPT": script, "HERMES_FAKE_GATEWAY_OWNER": strconv.Itoa(owner.Process.Pid)}.Lookup,
			Stdout: out,
			Exit:   func(int) {},
		})
	}()
	<-out.seen
	require.NoError(t, owner.Process.Kill())
	_ = owner.Wait()
	require.Equal(t, 0, <-done)
}

func TestRunServeStopsAtOnceWhenItsOwnerIsGone(t *testing.T) {
	owner := exec.CommandContext(context.Background(), "true")
	require.NoError(t, owner.Run())
	got := Run(context.Background(), environment.Environment{
		Args:   []string{"gateway", "run"},
		Lookup: flowskit.Environ{"CROWBAR_FAKE_SCRIPT": flowskit.ScriptFile(t, textScript), "HERMES_FAKE_GATEWAY_OWNER": strconv.Itoa(owner.Process.Pid)}.Lookup,
		Stdout: &bytes.Buffer{},
		Exit:   func(int) {},
	})
	require.Equal(t, 0, got)
}

func TestUntilOwnerExitsKeepsRunningWhileTheOwnerLives(t *testing.T) {
	owner := exec.CommandContext(context.Background(), "sleep", "600")
	require.NoError(t, owner.Start())
	t.Cleanup(func() { _ = owner.Process.Kill() })

	ctx, cancel := untilOwnerExits(context.Background(), owner.Process.Pid)
	defer cancel()

	require.NoError(t, ctx.Err())
}
