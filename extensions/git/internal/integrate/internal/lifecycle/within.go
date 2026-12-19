package lifecycle

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retrystate"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

func (s *Session) Open(
	space string,
	j Job,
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

func (s *Session) Finish(
	space string,
	j Job,
	operation port.Operation,
	note string,
	cause error,
) error {
	s.release(space, j.Keys)
	return s.conclude(operation, note, cause)
}

func (s *Session) hold(
	space string,
	j Job,
) error {
	busy := kind.State{Phase: kind.PhaseBusy, Detail: j.Busy}
	for _, key := range j.Keys {
		if err := s.deps.Folders.SetState(space, key, busy); err != nil {
			return fmt.Errorf("integrate: hold %s: %w", key, err)
		}
	}
	return nil
}

func (s *Session) release(
	space string,
	keys []string,
) {
	if err := s.Ready(space, keys); err != nil {
		s.deps.Logger.Warn(err.Error() + " (continuing)")
	}
}

func (s *Session) Ready(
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

func (s *Session) conclude(
	operation port.Operation,
	note string,
	cause error,
) error {
	if cause != nil {
		s.warn(operation.Fail(cause.Error()))
		return cause
	}
	s.warn(operation.Succeed(note))
	return nil
}

func (s *Session) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("integrate: finish operation (continuing): " + err.Error())
}

func Failed(
	step string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("integrate: %s: %w", step, err)
}
