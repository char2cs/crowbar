package integrate

import (
	"errors"
	"fmt"
)

func (s *Service) open(
	space string,
	j job,
) (
	operation Operation,
	err error,
) {
	operation, err = s.deps.Operations.Start(j.kind, j.label, j.keys[0])
	if err != nil {
		return nil, fmt.Errorf("integrate: start %s: %w", j.kind, err)
	}
	saved, err := retryState{Kind: RetryKind, Folders: j.keys}.encode()
	if err != nil {
		return nil, s.conclude(operation, "", err)
	}
	operation.SaveState(saved)
	if err = s.hold(space, j); err != nil {
		s.release(space, j.keys)
		return nil, s.conclude(operation, "", err)
	}
	return operation, nil
}

func (s *Service) finish(
	space string,
	j job,
	operation Operation,
	note string,
	cause error,
) error {
	s.release(space, j.keys)
	return s.conclude(operation, note, cause)
}

func (s *Service) hold(
	space string,
	j job,
) error {
	busy := State{Phase: PhaseBusy, Detail: j.busy}
	for _, key := range j.keys {
		if err := s.deps.Folders.SetState(space, key, busy); err != nil {
			return fmt.Errorf("integrate: hold %s: %w", key, err)
		}
	}
	return nil
}

func (s *Service) release(
	space string,
	keys []string,
) {
	if err := s.ready(space, keys); err != nil {
		s.deps.Logger.Warn(err.Error() + " (continuing)")
	}
}

func (s *Service) ready(
	space string,
	keys []string,
) error {
	var failures []error
	for _, key := range keys {
		failures = append(failures, s.deps.Folders.SetState(space, key, State{Phase: PhaseReady}))
	}
	if err := errors.Join(failures...); err != nil {
		return fmt.Errorf("integrate: ready folders: %w", err)
	}
	return nil
}

func (s *Service) conclude(
	operation Operation,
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

func (s *Service) warn(err error) {
	if err == nil {
		return
	}
	s.deps.Logger.Warn("integrate: finish operation (continuing): " + err.Error())
}

func failed(
	step string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("integrate: %s: %w", step, err)
}
