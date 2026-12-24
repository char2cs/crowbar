package supplier

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

var (
	ErrProviderExitedDuringStartup = fmt.Errorf("%w", problem.New(
		problem.FailedDependency,
		"lifecycle: spawn runner: provider process exited during startup",
	))
	ErrSessionRefused = fmt.Errorf("%w", problem.New(
		problem.SessionLost,
		"lifecycle: spawn runner: the provider refused the session this thread resumes",
	))
	ErrPromptUndeliverable = fmt.Errorf("%w", problem.New(
		problem.BadGateway,
		"lifecycle: spawn runner: the prompt this spawn carries reached no carrier",
	))
)

type NotStarted struct {
	said  error
	cause error
}

func NewNotStarted(
	code problem.Code,
	message string,
	cause error,
) *NotStarted {
	return &NotStarted{said: problem.New(code, message), cause: cause}
}

func (e *NotStarted) Error() string {
	return "lifecycle: spawn runner: agent not started: " + e.cause.Error()
}

func (e *NotStarted) Detail() string {
	return e.said.Error()
}

func (e *NotStarted) Unwrap() error {
	return e.said
}

func ProgramRefused(
	provider string,
	program string,
	cause error,
) (
	*NotStarted,
	bool,
) {
	if missing(cause) {
		return NewNotStarted(problem.FailedDependency, "Crowbar couldn’t find the "+provider+
			" command on this machine. Install it and make sure it’s on your PATH, then try again.", cause), true
	}
	if errors.Is(cause, fs.ErrPermission) {
		return NewNotStarted(problem.AgentNotStarted, "Crowbar isn’t allowed to run the "+provider+
			" command. Check the program’s permissions: "+program, cause), true
	}
	return nil, false
}

func missing(
	cause error,
) bool {
	absent := []error{terminal.ErrCommandNotFound, exec.ErrNotFound, fs.ErrNotExist}
	return slices.ContainsFunc(absent, func(target error) bool {
		return errors.Is(cause, target)
	})
}
