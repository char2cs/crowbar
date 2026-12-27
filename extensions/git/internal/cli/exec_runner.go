package cli

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

const (
	noDirMessage      = "no working directory given"
	fatalExitCode     = 128
	optionalLocksKey  = "GIT_OPTIONAL_LOCKS"
	optionalLocksOff  = "0"
	diffCommand       = "diff"
	configFlag        = "-c"
	indexLeftAlone    = "diff.autoRefreshIndex=false"
	localeKey         = "LC_ALL"
	untranslated      = "C.UTF-8"
	languageKey       = "LANGUAGE"
	english           = "en"
	lockRetryAttempts = 3
	lockRetryBackoff  = 150 * time.Millisecond
	staleLockMaxAge   = 10 * time.Second
)

type execRunner struct {
	process spawn.Process
	clock   port.Clock
	files   port.Disk
}

func New(
	process spawn.Process,
	clock port.Clock,
	files port.Disk,
) Runner {
	return &execRunner{process: process, clock: clock, files: files}
}

func (r *execRunner) Run(req Request) (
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

func (r *execRunner) runGit(req Request) (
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

func (r *execRunner) removeStaleLock(path string) bool {
	if path == "" {
		return false
	}
	entry, err := r.files.Stat(path)
	if err != nil {
		return false
	}
	if entry.ModifiedMs <= math.MaxInt64 && r.clock.Now().Sub(time.UnixMilli(int64(entry.ModifiedMs))) < staleLockMaxAge {
		return false
	}
	return r.files.Remove(path) == nil
}

func (r *execRunner) exec(req Request) (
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
		cmd.Args, cmd.Env = readOnly(req.Args), gitEnv()
	}
	return cmd
}

func readOnly(args []string) []string {
	if len(args) == 0 || args[0] != diffCommand {
		return args
	}
	return append([]string{configFlag, indexLeftAlone}, args...)
}

func gitEnv() []spawn.Pair {
	return []spawn.Pair{
		{Key: optionalLocksKey, Value: optionalLocksOff},
		{Key: localeKey, Value: untranslated},
		{Key: languageKey, Value: english},
	}
}

const (
	indexLockFailure = "index.lock': File exists"
	lockPathPrefix   = "Unable to create '"
	lockPathSuffix   = ".lock"
	quote            = "'"
)

func isIndexLockFailure(result Result) bool {
	return result.ExitCode != 0 && strings.Contains(result.Stderr, indexLockFailure)
}

func lockPath(result Result) string {
	rest := result.Stderr
	for {
		_, after, found := strings.Cut(rest, lockPathPrefix)
		if !found {
			return ""
		}
		candidate, remainder, closed := strings.Cut(after, quote)
		if closed && strings.HasSuffix(candidate, lockPathSuffix) {
			return candidate
		}
		rest = remainder
	}
}
