package stage_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

type labelledCommands struct{ label string }

func (labelledCommands) Run(
	context.Context,
	string,
	...string,
) (
	cli.CLIResult,
	error,
) {
	return cli.CLIResult{}, nil
}

type targetCase struct {
	name      string
	host      string
	wantLabel string
	wantErr   error
}

func checkTarget(
	t *testing.T,
	session stage.Session,
	tc targetCase,
) {
	t.Helper()
	got, err := session.Target(tc.host)
	require.ErrorIs(t, err, tc.wantErr)
	if tc.wantErr == nil {
		labelled, ok := got.Commands.(labelledCommands)
		require.True(t, ok)
		require.Equal(t, tc.wantLabel, labelled.label)
	}
}

func TestSession_Target(t *testing.T) {
	session := stage.Session{
		Commands: labelledCommands{label: "main"},
		Hosts:    map[string]endpoint.Host{"remote": {Commands: labelledCommands{label: "remote"}}},
	}
	tests := []targetCase{
		{name: "the main engine", wantLabel: "main"},
		{name: "a declared host", host: "remote", wantLabel: "remote"},
		{name: "an unknown host", host: "ghost", wantErr: stage.ErrUnknownHost},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkTarget(t, session, tc)
		})
	}
}

type reapedEngine struct {
	*engine.Process
	address string
}

func (e reapedEngine) Address() string {
	return e.address
}

func (e reapedEngine) WaitHealthy(
	context.Context,
) error {
	return nil
}

func buildHermesFake(
	t *testing.T,
) string {
	t.Helper()
	compiler, err := exec.LookPath("go")
	require.NoError(t, err)
	binary := filepath.Join(t.TempDir(), "hermes")
	output, err := exec.CommandContext(t.Context(), compiler, "build", "-o", binary, "../../fake/hermes/cmd").CombinedOutput()
	require.NoError(t, err, string(output))
	return binary
}

func gatewayPID(
	t *testing.T,
	home sandbox.Home,
) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home.Root, ".hermes-fake-gateway"))
	require.NoError(t, err)
	var state struct {
		PID int `json:"pid"`
	}
	require.NoError(t, json.Unmarshal(data, &state))
	return state.PID
}

func requireProcessGone(
	t *testing.T,
	pid int,
) {
	t.Helper()
	require.Eventually(t, func() bool {
		return syscall.Kill(pid, 0) != nil
	}, 10*time.Second, 10*time.Millisecond)
}

type gatewayRig struct {
	*liverig.LiveRig
	t        *testing.T
	binary   string
	gateways []int
	engines  []int
}

func (g *gatewayRig) start(
	ctx context.Context,
	spec engine.Spec,
) (
	boot.Engine,
	error,
) {
	process, err := engine.Start(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("start gateway engine: %w", err)
	}
	pid := gatewayPID(g.t, spec.Home)
	g.t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	require.NoError(g.t, syscall.Kill(pid, 0))
	g.gateways = append(g.gateways, pid)
	g.engines = append(g.engines, process.PID())
	return reapedEngine{Process: process, address: g.Address}, nil
}

func TestLiveSessionLeavesNoFakeGatewayBehind(t *testing.T) {
	hermes := buildHermesFake(t)
	kill := condition.Fault{Kind: condition.FaultKill9}
	tests := []struct {
		name   string
		faults []condition.Fault
	}{
		{name: "ended normally"},
		{name: "engine killed with SIGKILL", faults: []condition.Fault{kill}},
		{name: "engine killed and restarted", faults: []condition.Fault{kill, {Kind: condition.FaultRestart}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newGatewayRig(t, hermes)
			ctx := context.Background()
			session, err := live.NewLive(rig.config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
			require.NoError(t, err)

			injectAll(ctx, t, session, tc.faults)
			_ = session.Close(ctx)

			require.NotEmpty(t, rig.gateways)
			requireAllGone(t, rig.gateways)
		})
	}
}

func TestLiveGatewayExitsWithItsEngineWhenTheHarnessDies(t *testing.T) {
	rig := newGatewayRig(t, buildHermesFake(t))
	ctx := context.Background()
	session, err := live.NewLive(rig.config()).Open(ctx, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close(ctx) })
	require.Len(t, rig.gateways, 1)

	require.NoError(t, syscall.Kill(rig.engines[0], syscall.SIGKILL))

	requireProcessGone(t, rig.gateways[0])
}

func newGatewayRig(
	t *testing.T,
	hermes string,
) (
	rig *gatewayRig,
) {
	t.Helper()
	rig = &gatewayRig{LiveRig: liverig.NewLiveRig(t), t: t}
	steps := filepath.Join(t.TempDir(), "steps.yaml")
	require.NoError(t, os.WriteFile(steps, []byte("steps:\n  - do: text\n    text: hi\n"), 0o600))
	body := "#!/bin/sh\nif [ \"$1\" = paths ]; then printf '{\"home\":\"%s/stub-crowbar\"}' \"$HOME\"; exit 0; fi\n" +
		"if [ \"$1\" != serve ]; then echo 'Pairing code 424242'; exit 0; fi\n" +
		"export " + fake.EnvScript + "=" + steps + "\n" + hermes + " gateway attach >/dev/null\n" +
		"echo 'crowbar: ready address=unix:///unused'\nexec sleep 300\n"
	rig.binary = filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(rig.binary, []byte(body), 0o700))
	return rig
}

func (g *gatewayRig) config() live.Config {
	cfg := g.Config()
	cfg.Start = g.start
	cfg.Binary = daemon.Binary{Path: g.binary}
	return cfg
}

func injectAll(
	ctx context.Context,
	t *testing.T,
	session stage.Session,
	faults []condition.Fault,
) {
	t.Helper()
	for _, injected := range faults {
		require.NoError(t, session.Faults.Inject(ctx, injected))
	}
}

func requireAllGone(
	t *testing.T,
	pids []int,
) {
	t.Helper()
	for _, pid := range pids {
		requireProcessGone(t, pid)
	}
}
