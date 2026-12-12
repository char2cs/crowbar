package reconcile

import (
	"context"
	"errors"
	"fmt"
	"sync"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	run := domainfolder.Task{Operation: op, Key: key, Consent: consent(op)}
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

func (s *StoredRemovals) release(
	ctx context.Context,
	op domainoperation.Operation,
) (
	blocked bool,
	err error,
) {
	snapshot, err := s.folders.Tree(ctx, op.Space)
	if err != nil {
		return false, fmt.Errorf("reconcile: stored %s: read tree: %w", op.ID, err)
	}
	busy := busyUnderOthers(snapshot.Tree, op)
	var failures []error
	for _, held := range busy {
		failures = append(failures, s.cancelSetup(ctx, held))
	}
	return len(busy) > 0, errors.Join(failures...)
}

func (s *StoredRemovals) cancelSetup(
	ctx context.Context,
	held domainfolder.Folder,
) error {
	id := held.ForThread().String()
	if id == "" {
		return nil
	}
	waiting, err := s.threads.Get(ctx, id)
	if problem.CodeOf(err) == problem.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: stored: read thread %s: %w", id, err)
	}
	if waiting.State != pendingState {
		return nil
	}
	_, err = s.threads.Delete(ctx, id)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("reconcile: stored: delete pending thread %s: %w", id, err)
	}
	return nil
}

func busyUnderOthers(
	tree domainfolder.Tree,
	op domainoperation.Operation,
) (
	busy []domainfolder.Folder,
) {
	for _, held := range tree.Folders() {
		if held.Owner().IsUser() || !within(tree, held, op.Folder) {
			continue
		}
		if held.State.Kind == domainfolder.StateBusy && held.State.Operation != op.ID {
			busy = append(busy, held)
		}
	}
	return busy
}

func within(
	tree domainfolder.Tree,
	held domainfolder.Folder,
	root string,
) bool {
	if root == "" {
		return true
	}
	for steps := len(tree.Folders()); steps >= 0; steps-- {
		if held.ID == root {
			return true
		}
		parent, found := tree.Folder(held.Parent)
		if !found {
			return false
		}
		held = parent
	}
	return false
}
