package job

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func (c *crew) program(
	ctx context.Context,
	order work.Order,
	values []string,
	streams program.Streams,
) (
	result work.Result,
) {
	if err := c.slots.Acquire(ctx, order.Owner, slot.Background); err != nil {
		return work.Result{Outcome: work.Cancelled, Reason: "cancelled"}
	}
	defer c.slots.Release(order.Owner)
	ctx, stop := c.limited(ctx, order)
	defer stop()
	exit, err := c.launch(ctx, *order.Program, values, streams)
	missing := errors.Is(err, fs.ErrNotExist) && c.resolver.Recover(order.Program.Name)
	if missing {
		exit, err = c.launch(ctx, *order.Program, values, streams)
	}
	return judge(ctx, order.Limit, exit, err)
}

func (c *crew) limited(
	ctx context.Context,
	order work.Order,
) (
	bounded context.Context,
	stop func(),
) {
	bounded, cancel := context.WithCancelCause(ctx)
	if order.Limit <= 0 {
		return bounded, func() { cancel(nil) }
	}
	expiry := c.timer.AfterFunc(order.Limit, func() { cancel(context.DeadlineExceeded) })
	return bounded, func() {
		expiry.Stop()
		cancel(nil)
	}
}

func (c *crew) launch(
	ctx context.Context,
	ordered work.Program,
	values []string,
	streams program.Streams,
) (
	exit program.Exit,
	err error,
) {
	command, err := c.command(ordered, values)
	if err != nil {
		return program.Exit{}, err
	}
	streams.Input = ordered.Stdin
	return c.runner.Run(ctx, command, streams)
}

func (c *crew) command(
	ordered work.Program,
	values []string,
) (
	command *exec.Cmd,
	err error,
) {
	dir, err := process.Workdir(ordered.Dir, ordered.Roots)
	if err != nil {
		return nil, err
	}
	path := c.resolver.Program(ordered.Name)
	if !filepath.IsAbs(path) {
		return nil, &fs.PathError{Op: "find program", Path: ordered.Name, Err: fs.ErrNotExist}
	}
	env, err := withSecrets(ordered, values)
	if err != nil {
		return nil, err
	}
	return &exec.Cmd{
		Path: path,
		Args: append([]string{path}, ordered.Args...),
		Dir:  dir,
		Env:  process.Environment(c.env, env, filepath.Dir(path)),
	}, nil
}

func withSecrets(
	ordered work.Program,
	values []string,
) (
	env []string,
	err error,
) {
	env = append(env, ordered.Env...)
	for index, each := range ordered.Secrets {
		unnameable := each.Target == "" || strings.Contains(each.Target, "=")
		if unnameable {
			return nil, fault.Invalid{Reason: "a secret's target can't name a variable"}
		}
		env = append(env, each.Target+"="+values[index])
	}
	return env, nil
}
