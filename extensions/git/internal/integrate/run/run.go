package run

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/retrystate"
)

func (s *openedSession) Open(
	space string,
	j lifecycle.Job,
) (
	operation port.Operation,
	err error,
) {
	operation, err = s.deps.Operations.Start(j.Kind, j.Label, j.Keys[0])
	if err != nil {
		return nil, fmt.Errorf("integrate: start %s: %w", j.Kind, err)
	}
	saved, err := retrystate.Encode(j.Keys)
	if err != nil {
		return nil, s.conclude(operation, "", err)
	}
	operation.SaveState(saved)
	if err = s.hold(space, j); err != nil {
		s.warnReady(s.Ready(space, j.Keys))
		return nil, s.conclude(operation, "", err)
	}
	return operation, nil
}

func (s *openedSession) Finish(
	space string,
	j lifecycle.Job,
	operation port.Operation,
	note string,
	cause error,
) error {
	released := s.Ready(space, j.Keys)
	s.warnReady(released)
	stranded := released != nil && problem.AsError(released).Kind == problem.KindConflict
	if cause == nil && stranded {
		cause = fmt.Errorf("integrate: finish %s: %w: %w", j.Kind, problem.Failed(j.Stranded), released)
	}
	return s.conclude(operation, note, cause)
}

func (s *openedSession) hold(
	space string,
	j lifecycle.Job,
) error {
	busy := kind.State{Phase: kind.PhaseBusy, Detail: j.Busy}
	for _, key := range j.Keys {
		if err := s.deps.Folders.SetState(space, key, busy); err != nil {
			return fmt.Errorf("integrate: hold %s: %w", key, err)
		}
	}
	return nil
}

func (s *openedSession) warnReady(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn(err.Error() + " (continuing)")
}

func (s *openedSession) Ready(
	space string,
	keys []string,
) error {
	var failures []error
	for _, key := range keys {
		failures = append(failures, s.deps.Folders.SetState(space, key, kind.State{Phase: kind.PhaseReady}))
	}
	if err := errors.Join(failures...); err != nil {
		return fmt.Errorf("integrate: ready folders: %w", err)
	}
	return nil
}

func (s *openedSession) conclude(
	operation port.Operation,
	note string,
	cause error,
) error {
	if cause != nil {
		s.deps.Logger.Warn("integrate: operation failed: " + cause.Error())
		s.warn(operation.Fail(problem.Readable(refuse.ActionError(cause))))
		return cause
	}
	s.warn(operation.Succeed(note))
	return nil
}

func (s *openedSession) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("integrate: finish operation (continuing): " + err.Error())
}
