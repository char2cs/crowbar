package process

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os/exec"
	"slices"
	"time"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type Exec struct {
	faults   *fault.Fake
	home     string
	commands []Command
}

func NewExec(
	faults *fault.Fake,
	home string,
) *Exec {
	return &Exec{faults: faults, home: home}
}

func (e *Exec) Run(cmd Command) (
	child *Child,
	err error,
) {
	if err = e.faults.Trip(fault.CallProcessRun); err != nil {
		return nil, err
	}
	e.commands = append(e.commands, cmd)
	ctx, cancel := deadlineContext(cmd)
	defer cancel()
	proc, err := commandOf(ctx, cmd)
	if err != nil {
		return nil, err
	}
	proc.Dir = cmd.Cwd
	proc.Env = append(hermeticEnv(e.home), envPairs(cmd.Env)...)
	proc.Stdin = bytes.NewReader(cmd.Stdin)
	var stdout, stderr bytes.Buffer
	proc.Stdout = &stdout
	proc.Stderr = &stderr
	exit, err := exitStatus(ctx, proc.Run())
	if err != nil {
		return nil, err
	}
	return NewChild(outputChunks(stdout.Bytes(), stderr.Bytes()), exit), nil
}

func (e *Exec) Commands() []Command {
	return slices.Clone(e.commands)
}

func deadlineContext(cmd Command) (
	context.Context,
	context.CancelFunc,
) {
	if cmd.TimeoutMs == nil {
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), time.Duration(*cmd.TimeoutMs)*time.Millisecond)
}

func exitStatus(
	ctx context.Context,
	runErr error,
) (
	exit int32,
	err error,
) {
	if runErr == nil {
		return 0, nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return 0, fault.NewError(fault.KindTimeout, runErr.Error())
	}
	var exited *exec.ExitError
	if errors.As(runErr, &exited) {
		return int32(max(min(exited.ExitCode(), math.MaxInt32), math.MinInt32)), nil
	}
	return 0, fault.NewError(fault.KindUnavailable, runErr.Error())
}

func commandOf(
	ctx context.Context,
	cmd Command,
) (
	proc *exec.Cmd,
	err error,
) {
	switch cmd.Template {
	case "git":
		proc = exec.CommandContext(ctx, "git")
	case "sh":
		proc = exec.CommandContext(ctx, "sh")
	default:
		return nil, fault.NewError(fault.KindUnavailable, "no program for "+cmd.Template)
	}
	proc.Args = append(proc.Args, cmd.Args...)
	return proc, nil
}

func outputChunks(
	stdout []byte,
	stderr []byte,
) (chunks []Chunk) {
	if len(stdout) > 0 {
		chunks = append(chunks, Chunk{Data: stdout})
	}
	if len(stderr) > 0 {
		chunks = append(chunks, Chunk{Stderr: true, Data: stderr})
	}
	return chunks
}

func envPairs(pairs []view.Pair) (env []string) {
	for _, keyValue := range pairs {
		env = append(env, keyValue.Key+"="+keyValue.Value)
	}
	return env
}
