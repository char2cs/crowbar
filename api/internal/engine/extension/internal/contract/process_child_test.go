package contract_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestProcessChildKillStopsTheProcess(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	result, err := h.process(grantBook{processGrant: nil}).Run(h.ctx(), h.shell(`exec sleep 30`))
	require.NoError(t, err)

	require.NoError(t, result.Ok.Kill(h.ctx()))

	waited, err := result.Ok.Wait(h.ctx())
	require.NoError(t, err)
	require.Equal(t, wit.Result[int32, wit.Error]{Err: wit.ErrorCancelled{}, Failed: true}, waited)
	require.NoError(t, result.Ok.Drop(h.ctx()))
}

func TestProcessChildReadsStdoutThenStderrThenEnds(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	result, err := h.process(grantBook{processGrant: nil}).Run(h.ctx(), h.shell(`echo out; echo err >&2`))
	require.NoError(t, err)

	stdout, stderr := drain(t, h, result.Ok)

	require.Equal(t, "out\n", stdout)
	require.Equal(t, "err\n", stderr)
	ended, err := result.Ok.Read(h.ctx())
	require.NoError(t, err)
	require.Equal(t, wit.Result[*wit.ProcessChunk, wit.Error]{}, ended)
}

func drain(
	t *testing.T,
	h *harness,
	child wit.ProcessChild,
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
	h *harness,
	child wit.ProcessChild,
) (
	chunk *wit.ProcessChunk,
) {
	t.Helper()
	result, err := child.Read(h.ctx())
	require.NoError(t, err)
	require.False(t, result.Failed)
	return result.Ok
}

func record(
	chunk wit.ProcessChunk,
	stdout *strings.Builder,
	stderr *strings.Builder,
) {
	switch value := chunk.(type) {
	case wit.ProcessChunkStdout:
		stdout.Write(value.Value)
	case wit.ProcessChunkStderr:
		stderr.Write(value.Value)
	}
}
