package crash

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

var ErrArgument = errors.New("invalid call argument")

const (
	trappedKind  = "trapped"
	outOfCPUKind = "out of CPU time"
	timedOutKind = "timed out"
	summary      = "%s crashed: %s"
	stoppedCause = "%w: %w"
)

type Error struct {
	Action string
	Cause  error
}

func (e *Error) Error() string {
	return fmt.Sprintf(summary, e.Action, e.Cause)
}

func (e *Error) StoppedBy(cause error) {
	e.Cause = fmt.Errorf(stoppedCause, cause, e.Cause)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func (e *Error) Kind() string {
	if errors.Is(e.Cause, budget.ErrCPUBudget) {
		return outOfCPUKind
	}
	if budget.Expired(e.Cause) {
		return timedOutKind
	}
	return trappedKind
}

func (e *Error) Summary() string {
	return fmt.Sprintf(summary, e.Action, e.Kind())
}
