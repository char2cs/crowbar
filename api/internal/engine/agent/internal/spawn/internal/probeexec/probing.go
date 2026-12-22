package probeexec

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

const (
	probeMaxStderr    = 256 << 10
	probeConnectLimit = 64 << 10
	probeWorkdirEnv   = "PWD"
)

type probing struct {
	bin       env.BinPath
	acquire   spawnarg.Acquire
	call      Call
	newRunner func(spawnarg.RunnerOptions) process.Probe
}

func NewExecutor(
	bin env.BinPath,
	acquire spawnarg.Acquire,
	call Call,
	newRunner func(spawnarg.RunnerOptions) process.Probe,
) Executor {
	return &probing{bin: bin, acquire: acquire, call: call, newRunner: newRunner}
}

func (e *probing) Executable(
	cmd string,
) string {
	return e.bin.Resolve(cmd)
}

func (e *probing) Command(
	d *descriptor.Descriptor,
	cwd string,
	opts spawn.ProbeOptions,
	maxStdout int,
) process.Probe {
	return e.newRunner(spawnarg.RunnerOptions{
		Executable: procenv.ResolveExecutable(d.Spawn.Cmd, probeBaseEnv(opts), binpath.Resolve),
		Cwd:        cwd,
		Env:        probeEnv(d, cwd, opts),
		MaxStdout:  maxStdout,
		MaxStderr:  probeMaxStderr,
		Acquire:    e.acquire,
	})
}

func (e *probing) Call(
	ctx context.Context,
	d *descriptor.Descriptor,
	cwd string,
	opts spawn.ProbeOptions,
	method string,
	params map[string]any,
) (
	[]byte,
	error,
) {
	raw, err := e.call(ctx, d, Endpoint{
		Argv: d.Runtime.API.Connect,
		Env:  probeEnv(d, cwd, opts),
		Run:  e.connect(cwd),
	}, method, params)
	if err != nil {
		return nil, fmt.Errorf("spawn: probe call %s: %s: %w", d.ID, method, err)
	}
	return raw, nil
}

func (e *probing) connect(
	cwd string,
) ProbeConnect {
	return func(
		ctx context.Context,
		argv []string,
		environ []string,
	) (
		[]byte,
		error,
	) {
		return e.newRunner(spawnarg.RunnerOptions{
			Executable: procenv.ResolveExecutable(argv[0], environ, binpath.Resolve),
			Cwd:        cwd,
			Env:        environ,
			MaxStdout:  probeConnectLimit,
			MaxStderr:  probeMaxStderr,
			Acquire:    e.acquire,
		}).Run(ctx, argv[1:])
	}
}

func probeBaseEnv(
	opts spawn.ProbeOptions,
) []string {
	if opts.Env == nil {
		return os.Environ()
	}
	return opts.Env
}

func probeEnv(
	d *descriptor.Descriptor,
	cwd string,
	opts spawn.ProbeOptions,
) []string {
	return procenv.ReplaceEnv(procenv.ClearEnv(probeBaseEnv(opts), d.Spawn.Env.Clear), probeWorkdirEnv, cwd)
}
