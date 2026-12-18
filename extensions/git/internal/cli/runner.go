package cli

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

const (
	noDirMessage      = "no working directory given"
	fatalExitCode     = 128
	optionalLocksKey  = "GIT_OPTIONAL_LOCKS"
	optionalLocksOff  = "0"
	lockRetryAttempts = 3
	lockRetryBackoff  = 150 * time.Millisecond
	staleLockMaxAge   = 10 * time.Second
)

type Runner struct {
	process spawn.Process
	clock   clock.Clock
	files   file.Files
}

func New(
	process spawn.Process,
	clock clock.Clock,
	files file.Files,
) *Runner {
	return &Runner{process: process, clock: clock, files: files}
}

func (r *Runner) Run(req Request) (
	result Result,
	err error,
) {
	if req.Cwd == "" {
		return Result{Stderr: noDirMessage, ExitCode: fatalExitCode}, nil
	}
	if req.Template == TemplateGit {
		return r.runGit(req)
	}
	return r.exec(req)
}

func (r *Runner) runGit(req Request) (
	result Result,
	err error,
) {
	for attempt := range lockRetryAttempts {
		if attempt > 0 {
			r.clock.Sleep(lockRetryBackoff)
		}
		result, err = r.exec(req)
		if err != nil || !isIndexLockFailure(result) {
			return result, err
		}
	}
	if !r.removeStaleLock(lockPath(result)) {
		return result, nil
	}
	return r.exec(req)
}

func (r *Runner) removeStaleLock(path string) bool {
	if path == "" {
		return false
	}
	entry, err := r.files.Stat(path)
	if err != nil {
		return false
	}
	age := r.clock.Now().Sub(time.UnixMilli(int64(entry.ModifiedMs)))
	if age < staleLockMaxAge {
		return false
	}
	return r.files.Remove(path) == nil
}

func (r *Runner) exec(req Request) (
	result Result,
	err error,
) {
	child, err := r.process.Run(commandOf(req))
	if err != nil {
		return Result{}, fmt.Errorf("cli: run %s: %w", req.Template, err)
	}
	return collect(req.Template, child)
}

func commandOf(req Request) (cmd spawn.Command) {
	timeout := req.Timeout
	if timeout == 0 {
		timeout = TimeoutLocal
	}
	cmd = spawn.Command{
		Template:  req.Template,
		Args:      req.Args,
		Cwd:       req.Cwd,
		Stdin:     req.Stdin,
		TimeoutMs: uint32(timeout / time.Millisecond),
	}
	if req.Template == TemplateGit {
		cmd.Env = []spawn.Pair{{Key: optionalLocksKey, Value: optionalLocksOff}}
	}
	return cmd
}
