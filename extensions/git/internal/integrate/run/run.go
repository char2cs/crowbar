package run

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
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
		s.release(space, j.Keys)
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
	s.release(space, j.Keys)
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

func (s *openedSession) release(
	space string,
	keys []string,
) {
	if err := s.Ready(space, keys); err != nil {
		s.deps.Logger.Warn(err.Error() + " (continuing)")
	}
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
		reason := problem.Readable(cause)
		s.explain(reason, cause)
		s.warn(operation.Fail(reason))
		return cause
	}
	s.warn(operation.Succeed(note))
	return nil
}

func (s *openedSession) explain(
	reason string,
	cause error,
) {
	if reason != cause.Error() {
		s.deps.Logger.Warn("integrate: " + cause.Error())
	}
}

func (s *openedSession) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("integrate: finish operation (continuing): " + err.Error())
}
