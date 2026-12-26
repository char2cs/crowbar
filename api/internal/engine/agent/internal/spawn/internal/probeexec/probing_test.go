package probeexec_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

type binPathStub map[string]string

func (b binPathStub) Resolve(name string) string {
	return b[name]
}

type recordedRunner struct {
	options spawnarg.RunnerOptions
	argv    []string
	out     []byte
}

func (r *recordedRunner) Run(
	_ context.Context,
	argv []string,
) (
	[]byte,
	error,
) {
	r.argv = argv
	return r.out, nil
}

func recording(
	into *recordedRunner,
) func(spawnarg.RunnerOptions) process.Probe {
	return func(options spawnarg.RunnerOptions) process.Probe {
		into.options = options
		return into
	}
}

func noopAcquire(
	context.Context,
) (
	func(),
	error,
) {
	return func() {}, nil
}

func probeDescriptor(clear ...string) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "p"}
	d.Spawn.Cmd = "/opt/bin/provider"
	d.Spawn.Env.Clear = clear
	return d
}

func TestProbeExecutor_Executable(t *testing.T) {
	executor := probeexec.NewExecutor(binPathStub{"claude": "/opt/bin/claude"}, nil, nil, nil)

	assert.Equal(t, "/opt/bin/claude", executor.Executable("claude"))
}

func TestProbeExecutor_Command_BuildsTheRunnerFromTheDescriptor(t *testing.T) {
	var runner recordedRunner
	acquire := noopAcquire
	opts := spawn.ProbeOptions{Env: []string{"KEPT=1", "DROPPED=x", "PWD=/stale"}}

	got := probeexec.NewExecutor(nil, acquire, nil, recording(&runner)).
		Command(probeDescriptor("DROPPED"), "/work", opts, 1<<20)

	assert.Same(t, &runner, got)
	assert.Equal(t, "/opt/bin/provider", runner.options.Executable)
	assert.Equal(t, "/work", runner.options.Cwd)
	assert.Equal(t, []string{"KEPT=1", "PWD=/work"}, runner.options.Env)
	assert.Equal(t, 1<<20, runner.options.MaxStdout)
	assert.NotZero(t, runner.options.MaxStderr)
	assert.NotNil(t, runner.options.Acquire)
}

func TestProbeExecutor_Call_HandsTheConnectCommandAProbeEnvironment(t *testing.T) {
	d := probeDescriptor("DROPPED")
	d.Runtime.API.Connect = []string{"/opt/bin/provider", "connect"}
	runner := recordedRunner{out: []byte("connected")}
	var got probeexec.Endpoint
	call := func(
		ctx context.Context,
		_ *descriptor.Descriptor,
		endpoint probeexec.Endpoint,
		method string,
		_ map[string]any,
	) (
		[]byte,
		error,
	) {
		got = endpoint
		assert.Equal(t, "list", method)
		return endpoint.Run(ctx, endpoint.Argv, endpoint.Env)
	}
	opts := spawn.ProbeOptions{Env: []string{"KEPT=1", "DROPPED=x"}}

	raw, err := probeexec.NewExecutor(nil, nil, call, recording(&runner)).Call(t.Context(), d, "/work", opts, "list", nil)

	require.NoError(t, err)
	assert.Equal(t, "connected", string(raw))
	assert.Equal(t, d.Runtime.API.Connect, got.Argv)
	assert.Contains(t, got.Env, "KEPT=1")
	assert.NotContains(t, got.Env, "DROPPED=x")
	assert.Equal(t, []string{"connect"}, runner.argv)
}

func TestProbeExecutor_Call_AFailureNamesTheProviderAndMethod(t *testing.T) {
	failing := func(
		context.Context,
		*descriptor.Descriptor,
		probeexec.Endpoint,
		string,
		map[string]any,
	) (
		[]byte,
		error,
	) {
		return nil, errors.New("boom")
	}

	_, err := probeexec.NewExecutor(nil, nil, failing, nil).Call(t.Context(), probeDescriptor(), "/work", spawn.ProbeOptions{}, "list", nil)

	require.ErrorContains(t, err, "probe call p: list: boom")
}
