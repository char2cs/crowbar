package stored

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/step"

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

type storedRemovals struct {
	operations lookup.StoredOperations
	attempts   lookup.StoredAttempts
	settler    step.StoredSettler
	folders    lookup.StoredFolders
	threads    lookup.StoredThreads
	remover    interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	}
	runner  step.StoredRunner
	starter step.StoredStarter
	intents lookup.StoredIntents

	mu sync.Mutex
}

func New(
	operations lookup.StoredOperations,
	attempts lookup.StoredAttempts,
	settler step.StoredSettler,
	folders lookup.StoredFolders,
	threads lookup.StoredThreads,
	remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	},
	runner step.StoredRunner,
	starter step.StoredStarter,
	intents lookup.StoredIntents,
) Removals {
	return &storedRemovals{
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

func (s *storedRemovals) Run(
	ctx context.Context,
) error {
	return s.sweep(ctx, domainoperation.Accepted, storedConsent)
}

func (s *storedRemovals) Resume(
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

func (s *storedRemovals) sweep(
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
		if op.State == waiting && scope.IsRemoval(op) {
			failures = append(failures, s.settle(ctx, op, consent, unfinished))
		}
	}
	return errors.Join(failures...)
}

func (s *storedRemovals) settle(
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

func (s *storedRemovals) conclude(
	ctx context.Context,
	id string,
	runErr error,
) error {
	if runErr != nil {
		return s.refuse(ctx, id, runErr)
	}
	_, err := s.settler.Finish(ctx, id)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("reconcile: stored %s: finish: %w", id, err)
	}
	return nil
}

func carriedState(
	layout domaintree.Tree,
	op domainoperation.Operation,
	unfinished []domainoperation.Operation,
) json.RawMessage {
	if op.State != domainoperation.Lapsed {
		return nil
	}
	for _, held := range unfinished {
		if savedInside(layout, op, held) {
			return held.RetryState
		}
	}
	return nil
}

func (s *storedRemovals) refuse(
	ctx context.Context,
	id string,
	cause error,
) error {
	_, err := s.settler.Fail(ctx, id, cause)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("reconcile: stored %s: record refusal: %w", id, err)
	}
	return nil
}

func (s *storedRemovals) release(
	ctx context.Context,
	op domainoperation.Operation,
	layout domaintree.Tree,
) (
	blocked bool,
	err error,
) {
	busy := busyUnderOthers(layout, op)
	var failures []error
	for _, held := range busy {
		failures = append(failures, s.cancelSetup(ctx, held))
	}
	return len(busy) > 0, errors.Join(failures...)
}

func (s *storedRemovals) cancelSetup(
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
	if waiting.State != domainthread.PendingState {
		return nil
	}
	_, err = s.remover.Delete(ctx, id)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("reconcile: stored: delete pending thread %s: %w", id, err)
	}
	return nil
}

func busyUnderOthers(
	layout domaintree.Tree,
	op domainoperation.Operation,
) (
	busy []domainfolder.Folder,
) {
	for _, held := range layout.Folders() {
		if held.Owner().IsUser() || !scope.Within(layout, held, op.Folder) {
			continue
		}
		if held.State.Kind == domainfolder.StateBusy && held.State.Operation != op.ID {
			busy = append(busy, held)
		}
	}
	return busy
}

func (s *storedRemovals) Hold(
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

func (s *storedRemovals) attempt(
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
	if asksTheUser(consent, runErr) {
		return errors.Join(runErr, s.withdraw(ctx, op.ID))
	}
	return errors.Join(runErr, s.conclude(ctx, op.ID, runErr))
}

func asksTheUser(
	consent domainconsent.DeleteConsent,
	runErr error,
) bool {
	if runErr == nil || consent != domainconsent.KeepWorkAtRisk {
		return false
	}
	return strings.HasPrefix(problem.Of(runErr).Message, domainconsent.WorkAtRiskReason)
}

func (s *storedRemovals) withdraw(
	ctx context.Context,
	id string,
) error {
	_, err := s.settler.Cancel(ctx, id)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("reconcile: stored %s: withdraw: %w", id, err)
	}
	return nil
}

func (s *storedRemovals) abandon(
	ctx context.Context,
	id string,
	cause error,
) error {
	return errors.Join(cause, s.refuse(ctx, id, cause))
}

func savedInside(
	layout domaintree.Tree,
	root domainoperation.Operation,
	candidate domainoperation.Operation,
) bool {
	saved := candidate.Action == nil && len(candidate.RetryState) > 0
	return saved && scope.Inside(layout, root, candidate)
}
