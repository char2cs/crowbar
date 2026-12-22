package live

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
)

const (
	cliTimeout  = 20 * time.Second
	cliFailTail = 200
)

func (l *Session) RunCLI(
	ctx context.Context,
	args ...string,
) (
	string,
	error,
) {
	ctx, cancel := context.WithTimeout(ctx, cliTimeout)
	defer cancel()
	argv := append([]string{binpath.Resolve(l.descriptor.Spawn.Cmd)}, args...)
	command, err := process.NewCommand(argv, l.opts.Env, l.cwd)
	if err != nil {
		return "", err
	}
	var output bytes.Buffer
	command.Stdout, command.Stderr = &output, &output
	command.SysProcAttr = process.OwnGroup()
	if err = command.Start(); err != nil {
		return "", fmt.Errorf("conform: start %s: %w", argv[0], err)
	}
	release := process.KillOnDone(ctx, command)
	err = command.Wait()
	release()
	if err != nil {
		return output.String(), fmt.Errorf("%w: %s", err, process.Tail(output.String(), cliFailTail))
	}
	return output.String(), nil
}
