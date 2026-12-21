package processhost_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestProcessChildKillStopsTheProcess(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	result, err := h.process(grantBook{processGrant: nil}).Run(h.ctx(), h.shell(`exec sleep 30`))
	require.NoError(t, err)

	require.NoError(t, result.Ok.Kill(h.ctx()))

	waited, err := result.Ok.Wait(h.ctx())
	require.NoError(t, err)
	require.Equal(t, witabi.Result[int32, wittypes.Error]{Err: wittypes.ErrorCancelled{}, Failed: true}, waited)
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
	require.Equal(t, witabi.Result[*witprocess.Chunk, wittypes.Error]{}, ended)
}

func drain(
	t *testing.T,
	h *harness,
	child witprocess.Child,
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
	child witprocess.Child,
) (
	chunk *witprocess.Chunk,
) {
	t.Helper()
	result, err := child.Read(h.ctx())
	require.NoError(t, err)
	require.False(t, result.Failed)
	return result.Ok
}

func record(
	chunk witprocess.Chunk,
	stdout *strings.Builder,
	stderr *strings.Builder,
) {
	switch value := chunk.(type) {
	case witprocess.ChunkStdout:
		stdout.Write(value.Value)
	case witprocess.ChunkStderr:
		stderr.Write(value.Value)
	}
}

type harness struct {
	space  string
	home   string
	broker broker.Broker
	leases *failedCalls
	built  model.Context
}

func (h *harness) ctx() context.Context {
	return bound.Bind(context.Background(), h.built)
}

func (h *harness) gate(
	grants processgate.ProcessGrants,
) (
	gate *processgate.ProcessGate,
) {
	return processgate.NewProcessGate(importOwner, grants, h.leases)
}

func (h *harness) roots(
	allocated ...string,
) (
	roots *processgate.ProcessRoots,
) {
	return processgate.NewProcessRoots(importOwner, allocatedDirs{dirs: allocated})
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	trace trace.ID,
	reason string,
) error {
	f.traces = append(f.traces, trace)
	f.reasons = append(f.reasons, reason)
	return f.err
}

const (
	importOwner  extension.ID = "ext-a"
	importTrace  trace.ID     = "trace-1"
	shortWait                 = 50 * time.Millisecond
	notListed                 = "not in manifest"
	shellProgram              = "sh"
)

type allocatedDirs struct {
	dirs []string
	err  error
}

func (a allocatedDirs) Allocated(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	[]string,
	error,
) {
	return a.dirs, a.err
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

func refused(
	reason string,
) wittypes.Error {
	return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: reason}}
}

func sampleCall() scope.ContextCall {
	return scope.ContextCall{
		ContextScope: scope.ContextScope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}
