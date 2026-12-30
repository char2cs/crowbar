package processhost_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

const processGrant = "process:sh"

func shellTemplates() templateBook {
	return templateBook{shellProgram: {
		Program:  shellProgram,
		DenyArgs: []string{"-x"},
		Env:      []string{"GREETING", "LD_PRELOAD"},
	}}
}

func (h *harness) process(
	grants grantBook,
	allocated ...string,
) (
	process witprocess.Host,
) {
	return processhost.New(importOwner, h.gate(grants), h.roots(allocated...), shellTemplates(), h.broker, callstate.NewCallStates())
}

func (h *harness) shell(
	script string,
) (
	cmd witprocess.Command,
) {
	return witprocess.Command{Template: shellProgram, Args: []string{"-c", script}, Cwd: h.space}
}

func TestProcessRunChecksInOrder(t *testing.T) {
	denyX := []string{"-c", "exit 0", "-x"}
	tests := []struct {
		name       string
		grants     grantBook
		template   string
		args       []string
		want       wittypes.Error
		wantLeases int
	}{
		{name: "undeclared template is refused before the grant", grants: grantBook{"process:make": needsApproval("process:make")}, template: "make", want: refused(`template "make" is not declared by the manifest`)},
		{name: "missing grant ends the call and fails its leases", grants: grantBook{processGrant: needsApproval(processGrant)}, template: shellProgram, args: denyX, want: needsApprovalWire(processGrant), wantLeases: 1},
		{name: "unlisted grant is refused", grants: grantBook{}, template: shellProgram, args: denyX, want: refused(notListed)},
		{name: "arguments failing the template are invalid", grants: grantBook{processGrant: nil}, template: shellProgram, args: denyX, want: wittypes.ErrorInvalid{Value: "argument -x is not allowed"}},
		{name: "then the broker runs it", grants: grantBook{processGrant: nil}, template: shellProgram, args: []string{"-c", "exit 0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient)
			cmd := witprocess.Command{Template: tt.template, Args: tt.args, Cwd: h.space}

			result, err := h.process(tt.grants).Run(h.ctx(), cmd)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, h.leases.traces, tt.wantLeases)
		})
	}
}

func TestProcessRunStreamsOutputAndPassesOnlyTemplateVariables(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	cmd := h.shell(`echo "$GREETING|$LD_PRELOAD|$OTHER"; echo problem >&2; exit 3`)
	cmd.Env = []witabi.Tuple2[string, string]{{F0: "GREETING", F1: "hi"}, {F0: "LD_PRELOAD", F1: "x"}, {F0: "OTHER", F1: "y"}}

	result, err := h.process(grantBook{processGrant: nil}).Run(h.ctx(), cmd)

	require.NoError(t, err)
	require.False(t, result.Failed)
	stdout, stderr := drain(t, h, result.Ok)
	require.Equal(t, "hi||\n", stdout)
	require.Equal(t, "problem\n", stderr)
	code, err := result.Ok.Wait(h.ctx())
	require.NoError(t, err)
	require.Equal(t, witabi.Result[int32, wittypes.Error]{Ok: 3}, code)
}

func TestProcessRunFeedsStdin(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	cmd := h.shell(`cat`)
	stdin := []byte("piped")
	cmd.Stdin = &stdin

	result, err := h.process(grantBook{processGrant: nil}).Run(h.ctx(), cmd)

	require.NoError(t, err)
	stdout, _ := drain(t, h, result.Ok)
	require.Equal(t, "piped", stdout)
}

const (
	dirSpace     = "space"
	dirHome      = "home"
	dirAllocated = "allocated"
)

func (h *harness) dir(
	kind string,
	allocated string,
) (
	path string,
) {
	return map[string]string{dirSpace: h.space, dirHome: h.home, dirAllocated: allocated}[kind]
}

func TestProcessRunReachesOnlyTheSpaceRootAndAllocatedPaths(t *testing.T) {
	allocated := t.TempDir()
	tests := []struct {
		name    string
		dir     string
		granted []string
		wantErr bool
	}{
		{name: "space root", dir: dirSpace},
		{name: "allocated directory", dir: dirAllocated, granted: []string{allocated}},
		{name: "allocation never returned to this extension", dir: dirAllocated, wantErr: true},
		{name: "home outside the roots", dir: dirHome, granted: []string{allocated}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient)
			cmd := h.shell(`exit 0`)
			cmd.Cwd = h.dir(tt.dir, allocated)

			result, err := h.process(grantBook{processGrant: nil}, tt.granted...).Run(h.ctx(), cmd)

			require.NoError(t, err)
			require.Equal(t, tt.wantErr, result.Failed)
			require.Equal(t, tt.wantErr, result.Err != nil)
		})
	}
}

func TestProcessRunPassesTheCallTimeout(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	cmd := h.shell(`exec sleep 30`)
	limit := uint32(shortWait.Milliseconds())
	cmd.TimeoutMs = &limit

	result, err := h.process(grantBook{processGrant: nil}).Run(h.ctx(), cmd)

	require.NoError(t, err)
	waited, err := result.Ok.Wait(h.ctx())
	require.NoError(t, err)
	require.Equal(t, witabi.Result[int32, wittypes.Error]{Err: wittypes.ErrorTimeout{}, Failed: true}, waited)
}

func TestProcessDrainStopsChildrenStartedUnderTheRevokedGrant(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	process := h.process(grantBook{processGrant: nil})
	result, err := process.Run(h.ctx(), h.shell(`exec sleep 30`))
	require.NoError(t, err)

	revoke(h.ctx(), t, process, processGrant)

	waited, err := result.Ok.Wait(h.ctx())
	require.NoError(t, err)
	require.Equal(t, witabi.Result[int32, wittypes.Error]{Err: wittypes.ErrorCancelled{}, Failed: true}, waited)
}

func TestProcessDrainLeavesOtherGrantsChildrenRunning(t *testing.T) {
	tests := []struct {
		name    string
		revoked string
	}{
		{name: "another template's grant", revoked: "process:make"},
		{name: "a grant that spawns nothing", revoked: "fs:read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient)
			process := h.process(grantBook{processGrant: nil})
			result, err := process.Run(h.ctx(), h.shell(`exec sleep 30`))
			require.NoError(t, err)

			revoke(h.ctx(), t, process, tt.revoked)

			waiting, cancel := context.WithTimeout(h.ctx(), shortWait)
			defer cancel()
			waited, err := result.Ok.Wait(waiting)
			require.NoError(t, err)
			require.Equal(t, witabi.Result[int32, wittypes.Error]{Err: wittypes.ErrorTimeout{}, Failed: true}, waited)
			require.NoError(t, result.Ok.Kill(h.ctx()))
		})
	}
}

func needsApprovalWire(
	grant string,
) (
	wired wittypes.Error,
) {
	return wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: grant}}
}

type templateBook map[string]launch.Command

func (b templateBook) Template(
	_ extension.ID,
	name string,
) (
	command launch.Command,
	declared bool,
) {
	command, declared = b[name]
	return command, declared
}

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refuse(notListed)}
	}
	return result
}

func newHarness(
	t *testing.T,
	client *http.Client,
) (
	h *harness,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = shortWait
	limits.Grace = shortWait
	host, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		system.NewClock(),
		t.TempDir(),
		home,
		client,
		memoryVault{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	built := contextFor(event.UserOrigin())
	built.SpaceRoot = space
	built.TraceID = importTrace
	return &harness{
		space:  space,
		home:   home,
		broker: host,
		leases: &failedCalls{},
		built:  built,
	}
}

type memoryVault struct {
	items map[string]string
	err   error
}

func (m memoryVault) Get(
	key string,
) (
	value string,
	err error,
) {
	if m.err != nil {
		return "", m.err
	}
	value, ok := m.items[key]
	if !ok {
		return "", keychain.ErrSecretMissing
	}
	return value, nil
}

func (m memoryVault) Set(
	key string,
	value string,
) error {
	if m.err != nil {
		return m.err
	}
	m.items[key] = value
	return nil
}

func (m memoryVault) Delete(
	key string,
) error {
	delete(m.items, key)
	return nil
}

func contextFor(
	source event.Origin,
) model.Context {
	return model.Context{
		HostID:         "host",
		SpaceID:        "space-1",
		SpaceRoot:      "/work",
		FolderID:       "folder-1",
		FolderKey:      "repo:/a",
		ThreadID:       "thread-1",
		OwnedFolder:    "repo:/",
		Cwd:            "/work/a",
		TraceID:        "trace-1",
		IdempotencyKey: "key-1",
		Origin:         source,
		Deadline:       time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC).Add(ceiling.CallWallClock),
	}
}

func revoke(
	ctx context.Context,
	t *testing.T,
	process witprocess.Host,
	capability string,
) {
	t.Helper()
	drainer, ok := process.(interface {
		Drain(ctx context.Context, capability string)
	})
	require.True(t, ok)
	drainer.Drain(ctx, capability)
}

type countingCalls struct {
	held     int
	released int
}

func (c *countingCalls) HoldOpen(
	context.Context,
) (
	release func(),
) {
	c.held++
	return func() { c.released++ }
}

type launchRecorder struct {
	spec launch.Spec
}

func (r *launchRecorder) Run(
	_ context.Context,
	spec launch.Spec,
) (
	broker.Process,
	error,
) {
	r.spec = spec
	return nil, nil
}

func (r *launchRecorder) Drain(
	context.Context,
	launch.StopScope,
) {
}

func TestProcessRunHoldsTheOperationUntilTheChildExits(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	runner := &launchRecorder{}
	h.broker.Runner = runner
	calls := &countingCalls{}
	host := processhost.New(importOwner, h.gate(grantBook{processGrant: nil}), h.roots(), shellTemplates(), h.broker, calls)

	_, err := host.Run(h.ctx(), h.shell("exit 0"))

	require.NoError(t, err)
	require.Equal(t, 1, calls.held)
	require.Zero(t, calls.released)
	runner.spec.OnExit()
	require.Equal(t, 1, calls.released)
}
