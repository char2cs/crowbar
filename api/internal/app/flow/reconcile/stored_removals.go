package reconcile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	domainconsent "github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const busyMessage = "the folder is busy; try again when its setup has stopped"

type StoredRemovals struct {
	operations StoredOperations
	attempts   StoredAttempts
	settler    StoredSettler
	folders    StoredFolders
	threads    StoredThreads
	remover    interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	}
	runner  StoredRunner
	starter StoredStarter
	intents StoredIntents

	mu sync.Mutex
}

func NewStoredRemovals(
	operations StoredOperations,
	attempts StoredAttempts,
	settler StoredSettler,
	folders StoredFolders,
	threads StoredThreads,
	remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	},
	runner StoredRunner,
	starter StoredStarter,
	intents StoredIntents,
) (
	s *StoredRemovals,
) {
	return &StoredRemovals{
		operations: operations,
		attempts:   attempts,
		settler:    settler,
		folders:    folders,
		threads:    threads,
		remover:    remover,
		runner:     runner,
		starter:    starter,
		intents:    intents,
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
) domainconsent.DeleteConsent {
	return op.Consent
}

func resumeConsent(
	op domainoperation.Operation,
) domainconsent.DeleteConsent {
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
	consent func(op domainoperation.Operation) domainconsent.DeleteConsent,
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
			failures = append(failures, s.settle(ctx, op, consent, unfinished))
		}
	}
	return errors.Join(failures...)
}

func (s *StoredRemovals) settle(
	ctx context.Context,
	op domainoperation.Operation,
	consent func(op domainoperation.Operation) domainconsent.DeleteConsent,
	unfinished []domainoperation.Operation,
) error {
	snapshot, err := s.folders.Tree(ctx, op.Space)
	if err != nil {
		return fmt.Errorf("reconcile: stored %s: read tree: %w", op.ID, err)
	}
	blocked, err := s.release(ctx, op, snapshot.Tree)
	if err != nil || blocked {
		return err
	}
	key, err := s.attempts.BeginAttempt(ctx, op.ID)
	if err != nil {
		return fmt.Errorf("reconcile: stored %s: begin attempt: %w", op.ID, err)
	}
	run := owned.Task{Operation: op, Key: key, Consent: consent(op), State: carriedState(snapshot.Tree, op, unfinished)}
	return s.conclude(ctx, op.ID, s.runner.Run(ctx, run))
}

func (s *StoredRemovals) conclude(
	ctx context.Context,
	id string,
	runErr error,
) error {
	if runErr != nil {
		return s.refuse(ctx, id, runErr)
	}
	if _, err := s.settler.Finish(ctx, id); err != nil {
		return fmt.Errorf("reconcile: stored %s: finish: %w", id, err)
	}
	return nil
}

func carriedState(
	tree domaintree.Tree,
	op domainoperation.Operation,
	unfinished []domainoperation.Operation,
) json.RawMessage {
	if op.State != domainoperation.Lapsed {
		return nil
	}
	for _, held := range unfinished {
		if savedInside(tree, op, held) {
			return held.RetryState
		}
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
	tree domaintree.Tree,
) (
	blocked bool,
	err error,
) {
	busy := busyUnderOthers(tree, op)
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
	_, err = s.remover.Delete(ctx, id)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("reconcile: stored: delete pending thread %s: %w", id, err)
	}
	return nil
}

func busyUnderOthers(
	tree domaintree.Tree,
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
	tree domaintree.Tree,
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

func (s *StoredRemovals) Hold(
	ctx context.Context,
	req call.HoldRequest,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, err := s.starter.Start(ctx, fact.Spec{
		ID:      req.ID,
		Kind:    domainoperation.Kind(req.Action),
		Label:   req.Action,
		Subject: fact.Subject{Space: req.Space, Folder: req.Folder},
		Origin:  event.UserOrigin(),
	})
	if err != nil {
		return fmt.Errorf("reconcile: hold %s: start: %w", req.Action, err)
	}
	if op.State != domainoperation.Running || op.Action != nil {
		return nil
	}
	intent := fact.Intent{
		Origin:        op.Origin,
		Action:        &call.Action{ID: req.Action, Target: req.Folder, Values: req.Values},
		Consent:       req.Consent,
		ResumeConsent: req.ResumeConsent,
	}
	if err = s.intents.Store(ctx, op.ID, intent); err != nil {
		return s.abandon(ctx, op.ID, fmt.Errorf("reconcile: hold %s: store: %w", req.Action, err))
	}
	op.Action = intent.Action
	return s.attempt(ctx, op, req.Consent)
}

func (s *StoredRemovals) attempt(
	ctx context.Context,
	op domainoperation.Operation,
	consent domainconsent.DeleteConsent,
) error {
	snapshot, err := s.folders.Tree(ctx, op.Space)
	if err != nil {
		return s.abandon(ctx, op.ID, fmt.Errorf("reconcile: hold %s: read tree: %w", op.ID, err))
	}
	blocked, err := s.release(ctx, op, snapshot.Tree)
	if err != nil {
		return s.abandon(ctx, op.ID, err)
	}
	if blocked {
		return problem.New(problem.Conflict, busyMessage)
	}
	runErr := s.runner.Run(ctx, owned.Task{Operation: op, Key: op.AttemptKey(), Consent: consent})
	return errors.Join(runErr, s.conclude(ctx, op.ID, runErr))
}

func (s *StoredRemovals) abandon(
	ctx context.Context,
	id string,
	cause error,
) error {
	return errors.Join(cause, s.refuse(ctx, id, cause))
}

func savedInside(
	tree domaintree.Tree,
	root domainoperation.Operation,
	candidate domainoperation.Operation,
) bool {
	saved := candidate.Action == nil && len(candidate.RetryState) > 0
	return saved && inside(tree, root, candidate)
}
