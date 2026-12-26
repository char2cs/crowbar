package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const connectOutputLimit = 64 << 10

var errNoConnectCommand = errors.New("agent: conform connect: no command")

type serving struct {
	descriptor *descriptor.Descriptor
}

func NewServing(
	d *descriptor.Descriptor,
) descriptor.ServeOpener {
	return serving{descriptor: d}
}

func (s serving) OpenServe(
	ctx context.Context,
	command *exec.Cmd,
) (
	io.Closer,
	error,
) {
	stdio, err := protocol.StartServe(command)
	if err != nil {
		return nil, fmt.Errorf("agent: conform serve: %w", err)
	}
	conn, err := protocol.StartAPIDriver(ctx, s.descriptor, stdio, nil)
	if err != nil {
		return nil, fmt.Errorf("agent: conform serve: %w", err)
	}
	return conn, nil
}

func (s serving) OpenEndpoint(
	ctx context.Context,
	templates template.Values,
) (
	io.Closer,
	error,
) {
	if err := spawn.WriteMCPFiles(s.descriptor, templates); err != nil {
		return nil, fmt.Errorf("agent: conform endpoint: write the mcp files: %w", err)
	}
	endpoint := protocol.Endpoint{
		Argv: expandConnect(s.descriptor.Runtime.API.Connect, templates),
		Env:  spawn.ClearEnv(os.Environ(), s.descriptor.Spawn.Env.Clear),
		Run:  runConnect(templates.Cwd),
	}
	conn, err := protocol.StartAPIEndpoint(ctx, s.descriptor, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("agent: conform endpoint: %w", err)
	}
	return conn, nil
}

func expandConnect(
	argv []string,
	templates template.Values,
) (
	expanded []string,
) {
	expanded = make([]string, len(argv))
	for index, part := range argv {
		expanded[index] = spawn.Expand(part, templates)
	}
	return expanded
}

func runConnect(cwd string) protocol.ConnectExec {
	return func(
		ctx context.Context,
		argv []string,
		environ []string,
	) (
		[]byte,
		error,
	) {
		if len(argv) == 0 {
			return nil, errNoConnectCommand
		}
		return spawn.NewRunner(spawn.RunnerOptions{
			Executable: spawn.ResolveExecutable(argv[0], environ),
			Cwd:        cwd,
			Env:        environ,
			MaxStdout:  connectOutputLimit,
			MaxStderr:  connectOutputLimit,
		}).Run(ctx, argv[1:])
	}
}
