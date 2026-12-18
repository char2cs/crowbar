package processhost_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/processhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/processhost/processtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const processGrant = "process:sh"

func shellTemplates() gatetest.TemplateBook {
	return gatetest.TemplateBook{gatetest.ShellProgram: {
		Program:  gatetest.ShellProgram,
		DenyArgs: []string{"-x"},
		Env:      []string{"GREETING", "LD_PRELOAD"},
	}}
}

func TestProcessRunChecksInOrder(t *testing.T) {
	denyX := []string{"-c", "exit 0", "-x"}
	tests := []struct {
		name       string
		grants     gatetest.GrantBook
		template   string
		args       []string
		want       runtime.Error
		wantLeases int
	}{
		{name: "undeclared template is refused before the grant", grants: gatetest.GrantBook{"process:make": gatetest.NeedsApproval("process:make")}, template: "make", want: foldertest.Refused(`template "make" is not declared by the manifest`)},
		{name: "missing grant ends the call and fails its leases", grants: gatetest.GrantBook{processGrant: gatetest.NeedsApproval(processGrant)}, template: gatetest.ShellProgram, args: denyX, want: processtest.NeedsApprovalWire(processGrant), wantLeases: 1},
		{name: "unlisted grant is refused", grants: gatetest.GrantBook{}, template: gatetest.ShellProgram, args: denyX, want: foldertest.Refused(gatetest.NotListed)},
		{name: "arguments failing the template are invalid", grants: gatetest.GrantBook{processGrant: nil}, template: gatetest.ShellProgram, args: denyX, want: runtime.ErrorInvalid{Value: "argument -x is not allowed"}},
		{name: "then the broker runs it", grants: gatetest.GrantBook{processGrant: nil}, template: gatetest.ShellProgram, args: []string{"-c", "exit 0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
			cmd := runtime.ProcessCommand{Template: tt.template, Args: tt.args, Cwd: h.Space}

			result, err := processOf(h, tt.grants).Run(h.Ctx(), cmd)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, h.Leases.Traces, tt.wantLeases)
		})
	}
}

func TestProcessRunStreamsOutputAndPassesOnlyTemplateVariables(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	cmd := shellOf(h, `echo "$GREETING|$LD_PRELOAD|$OTHER"; echo problem >&2; exit 3`)
	cmd.Env = []runtime.Tuple2[string, string]{{F0: "GREETING", F1: "hi"}, {F0: "LD_PRELOAD", F1: "x"}, {F0: "OTHER", F1: "y"}}

	result, err := processOf(h, gatetest.GrantBook{processGrant: nil}).Run(h.Ctx(), cmd)

	require.NoError(t, err)
	require.False(t, result.Failed)
	stdout, stderr := drain(t, h, result.Ok)
	require.Equal(t, "hi||\n", stdout)
	require.Equal(t, "problem\n", stderr)
	code, err := result.Ok.Wait(h.Ctx())
	require.NoError(t, err)
	require.Equal(t, runtime.Result[int32, runtime.Error]{Ok: 3}, code)
}

func TestProcessRunFeedsStdin(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	cmd := shellOf(h, `cat`)
	stdin := []byte("piped")
	cmd.Stdin = &stdin

	result, err := processOf(h, gatetest.GrantBook{processGrant: nil}).Run(h.Ctx(), cmd)

	require.NoError(t, err)
	stdout, _ := drain(t, h, result.Ok)
	require.Equal(t, "piped", stdout)
}

const (
	dirSpace     = "space"
	dirHome      = "home"
	dirAllocated = "allocated"
)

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
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
			cmd := shellOf(h, `exit 0`)
			cmd.Cwd = dirOf(h, tt.dir, allocated)

			result, err := processOf(h, gatetest.GrantBook{processGrant: nil}, tt.granted...).Run(h.Ctx(), cmd)

			require.NoError(t, err)
			require.Equal(t, tt.wantErr, result.Failed)
			require.Equal(t, tt.wantErr, result.Err != nil)
		})
	}
}

func TestProcessRunPassesTheCallTimeout(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	cmd := shellOf(h, `exec sleep 30`)
	limit := uint32(gatetest.ShortWait.Milliseconds())
	cmd.TimeoutMs = &limit

	result, err := processOf(h, gatetest.GrantBook{processGrant: nil}).Run(h.Ctx(), cmd)

	require.NoError(t, err)
	waited, err := result.Ok.Wait(h.Ctx())
	require.NoError(t, err)
	require.Equal(t, runtime.Result[int32, runtime.Error]{Err: runtime.ErrorTimeout{}, Failed: true}, waited)
}

func TestProcessDrainStopsChildrenStartedUnderTheRevokedGrant(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	process := processOf(h, gatetest.GrantBook{processGrant: nil})
	result, err := process.Run(h.Ctx(), shellOf(h, `exec sleep 30`))
	require.NoError(t, err)

	process.Drain(h.Ctx(), processGrant)

	waited, err := result.Ok.Wait(h.Ctx())
	require.NoError(t, err)
	require.Equal(t, runtime.Result[int32, runtime.Error]{Err: runtime.ErrorCancelled{}, Failed: true}, waited)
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
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
			process := processOf(h, gatetest.GrantBook{processGrant: nil})
			result, err := process.Run(h.Ctx(), shellOf(h, `exec sleep 30`))
			require.NoError(t, err)

			process.Drain(h.Ctx(), tt.revoked)

			waiting, cancel := context.WithTimeout(h.Ctx(), gatetest.ShortWait)
			defer cancel()
			waited, err := result.Ok.Wait(waiting)
			require.NoError(t, err)
			require.Equal(t, runtime.Result[int32, runtime.Error]{Err: runtime.ErrorTimeout{}, Failed: true}, waited)
			require.NoError(t, result.Ok.Kill(h.Ctx()))
		})
	}
}

func processOf(
	h *gatetest.Harness,
	grants gatetest.GrantBook,
	allocated ...string,
) (
	process *processhost.Process,
) {
	return processhost.New(gatetest.ImportOwner, h.Gate(grants), h.Roots(allocated...), shellTemplates(), h.Broker)
}

func shellOf(
	h *gatetest.Harness,
	script string,
) (
	cmd runtime.ProcessCommand,
) {
	return runtime.ProcessCommand{Template: gatetest.ShellProgram, Args: []string{"-c", script}, Cwd: h.Space}
}

func dirOf(
	h *gatetest.Harness,
	kind string,
	allocated string,
) (
	path string,
) {
	return map[string]string{dirSpace: h.Space, dirHome: h.Home, dirAllocated: allocated}[kind]
}
