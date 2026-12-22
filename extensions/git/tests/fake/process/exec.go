package process

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os/exec"
	"path/filepath"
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
	proc := commandOf(ctx, cmd)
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
) *exec.Cmd {
	proc := exec.CommandContext(ctx, "git")
	proc.Path, proc.Err = cmd.Template, nil
	if filepath.Base(cmd.Template) == cmd.Template {
		proc.Path, proc.Err = exec.LookPath(cmd.Template)
	}
	proc.Args = append([]string{cmd.Template}, cmd.Args...)
	return proc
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
