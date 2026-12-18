package probeexec

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/procenv"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	probeMaxStderr    = 256 << 10
	probeConnectLimit = 64 << 10
	probeWorkdirEnv   = "PWD"
)

type ProbeExecutor struct {
	bin     port.BinPath
	acquire runproc.Acquire
	call    ProbeCall
}

func NewProbeExecutor(
	bin port.BinPath,
	acquire runproc.Acquire,
	call ProbeCall,
) *ProbeExecutor {
	return &ProbeExecutor{bin: bin, acquire: acquire, call: call}
}

func (e *ProbeExecutor) Executable(
	cmd string,
) string {
	return e.bin.Resolve(cmd)
}

func (e *ProbeExecutor) Command(
	d *descriptor.Descriptor,
	cwd string,
	opts model.ProbeOptions,
	maxStdout int,
) port.ProbeRunner {
	return runproc.NewRunner(runproc.RunnerOptions{
		Executable: procenv.ResolveExecutable(d.Spawn.Cmd, probeBaseEnv(opts)),
		Cwd:        cwd,
		Env:        probeEnv(d, cwd, opts),
		MaxStdout:  maxStdout,
		MaxStderr:  probeMaxStderr,
		Acquire:    e.acquire,
	})
}

func (e *ProbeExecutor) Call(
	ctx context.Context,
	d *descriptor.Descriptor,
	cwd string,
	opts model.ProbeOptions,
	method string,
	params map[string]any,
) (
	[]byte,
	error,
) {
	raw, err := e.call(ctx, d, ProbeEndpoint{
		Argv: d.Runtime.API.Connect,
		Env:  probeEnv(d, cwd, opts),
		Run:  e.connect(cwd),
	}, method, params)
	if err != nil {
		return nil, fmt.Errorf("spawn: probe call %s: %s: %w", d.ID, method, err)
	}
	return raw, nil
}

func (e *ProbeExecutor) connect(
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
		return runproc.NewRunner(runproc.RunnerOptions{
			Executable: procenv.ResolveExecutable(argv[0], environ),
			Cwd:        cwd,
			Env:        environ,
			MaxStdout:  probeConnectLimit,
			MaxStderr:  probeMaxStderr,
			Acquire:    e.acquire,
		}).Run(ctx, argv[1:])
	}
}

func probeBaseEnv(
	opts model.ProbeOptions,
) []string {
	if opts.Env == nil {
		return os.Environ()
	}
	return opts.Env
}

func probeEnv(
	d *descriptor.Descriptor,
	cwd string,
	opts model.ProbeOptions,
) []string {
	return procenv.ReplaceEnv(procenv.ClearEnv(probeBaseEnv(opts), d.Spawn.Env.Clear), probeWorkdirEnv, cwd)
}
