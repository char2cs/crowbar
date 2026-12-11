package reconcile

import (
	"context"
	"errors"
	"fmt"
	"sync"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type StoredRemovals struct {
	operations StoredOperations
	attempts   StoredAttempts
	settler    StoredSettler
	folders    StoredFolders
	threads    StoredThreads
	runner     StoredRunner

	mu sync.Mutex
}

func NewStoredRemovals(
	operations StoredOperations,
	attempts StoredAttempts,
	settler StoredSettler,
	folders StoredFolders,
	threads StoredThreads,
	runner StoredRunner,
) (
	s *StoredRemovals,
) {
	return &StoredRemovals{
		operations: operations,
		attempts:   attempts,
		settler:    settler,
		folders:    folders,
		threads:    threads,
		runner:     runner,
	}
}

func (s *StoredRemovals) Run(
	ctx context.Context,
) error {
	return s.sweep(ctx, domainoperation.Accepted, storedConsent)
}

func (s *StoredRemovals) Resume(
	ctx context.Context,
) error {
	return s.sweep(ctx, domainoperation.Lapsed, resumeConsent)
}

func storedConsent(
	op domainoperation.Operation,
) domainoperation.DeleteConsent {
	return op.Consent
}

func resumeConsent(
	op domainoperation.Operation,
) domainoperation.DeleteConsent {
	return op.ResumeConsent
}

func isRemoval(
	op domainoperation.Operation,
) bool {
	return op.Action != nil && op.Kind != domainoperation.ThreadCreate
}

func (s *StoredRemovals) sweep(
	ctx context.Context,
	waiting domainoperation.State,
	consent func(op domainoperation.Operation) domainoperation.DeleteConsent,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	unfinished, err := s.operations.Unfinished(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: stored: list unfinished operations: %w", err)
	}
	var failures []error
	for _, op := range unfinished {
		if op.State == waiting && isRemoval(op) {
			failures = append(failures, s.settle(ctx, op, consent))
		}
	}
	return errors.Join(failures...)
}

func (s *StoredRemovals) settle(
	ctx context.Context,
	op domainoperation.Operation,
	consent func(op domainoperation.Operation) domainoperation.DeleteConsent,
) error {
	blocked, err := s.release(ctx, op)
	if err != nil || blocked {
		return err
	}
	key, err := s.attempts.BeginAttempt(ctx, op.ID)
	if err != nil {
		return fmt.Errorf("reconcile: stored %s: begin attempt: %w", op.ID, err)
	}
	run := StoredRun{Operation: op, Key: key, Consent: consent(op)}
	if runErr := s.runner.Run(ctx, run); runErr != nil {
		return s.refuse(ctx, op.ID, runErr)
	}
	if _, err := s.settler.Finish(ctx, op.ID); err != nil {
		return fmt.Errorf("reconcile: stored %s: finish: %w", op.ID, err)
	}
	return nil
}

func (s *StoredRemovals) refuse(
	ctx context.Context,
	id string,
	cause error,
) error {
	if _, err := s.settler.Fail(ctx, id, cause); err != nil {
		return fmt.Errorf("reconcile: stored %s: record refusal: %w", id, err)
	}
	return nil
}
