package processhost_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestProcessChildKillStopsTheProcess(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	result, err := processOf(h, gatetest.GrantBook{processGrant: nil}).Run(h.Ctx(), shellOf(h, `exec sleep 30`))
	require.NoError(t, err)

	require.NoError(t, result.Ok.Kill(h.Ctx()))

	waited, err := result.Ok.Wait(h.Ctx())
	require.NoError(t, err)
	require.Equal(t, runtime.Result[int32, runtime.Error]{Err: runtime.ErrorCancelled{}, Failed: true}, waited)
	require.NoError(t, result.Ok.Drop(h.Ctx()))
}

func TestProcessChildReadsStdoutThenStderrThenEnds(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	result, err := processOf(h, gatetest.GrantBook{processGrant: nil}).Run(h.Ctx(), shellOf(h, `echo out; echo err >&2`))
	require.NoError(t, err)

	stdout, stderr := drain(t, h, result.Ok)

	require.Equal(t, "out\n", stdout)
	require.Equal(t, "err\n", stderr)
	ended, err := result.Ok.Read(h.Ctx())
	require.NoError(t, err)
	require.Equal(t, runtime.Result[*runtime.ProcessChunk, runtime.Error]{}, ended)
}

func drain(
	t *testing.T,
	h *gatetest.Harness,
	child runtime.ProcessChild,
) (
	stdout string,
	stderr string,
) {
	t.Helper()
	var out, errs strings.Builder
	for chunk := nextChunk(t, h, child); chunk != nil; chunk = nextChunk(t, h, child) {
		record(*chunk, &out, &errs)
	}
	return out.String(), errs.String()
}

func nextChunk(
	t *testing.T,
	h *gatetest.Harness,
	child runtime.ProcessChild,
) (
	chunk *runtime.ProcessChunk,
) {
	t.Helper()
	result, err := child.Read(h.Ctx())
	require.NoError(t, err)
	require.False(t, result.Failed)
	return result.Ok
}

func record(
	chunk runtime.ProcessChunk,
	stdout *strings.Builder,
	stderr *strings.Builder,
) {
	switch value := chunk.(type) {
	case runtime.ProcessChunkStdout:
		stdout.Write(value.Value)
	case runtime.ProcessChunkStderr:
		stderr.Write(value.Value)
	}
}
