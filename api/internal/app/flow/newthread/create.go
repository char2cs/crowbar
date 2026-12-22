package newthread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const operationLabel = "New thread"

func (f *Newthread) Create(
	ctx context.Context,
	req CreateRequest,
) (
	agent.Thread,
	error,
) {
	existing, err := f.threads.Get(ctx, req.ID)
	if err == nil {
		return existing, nil
	}
	if problem.CodeOf(err) != problem.NotFound {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: %w", req.ID, err)
	}
	if err := f.requireDeclared(ctx, req.Footer); err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: %w", req.ID, err)
	}
	if err := f.record(ctx, req); err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: %w", req.ID, err)
	}
	created, err := f.threads.Create(ctx, threadSpec(req))
	if err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: %w", req.ID, err)
	}
	return f.begin(ctx, req, created)
}

func (f *Newthread) requireDeclared(
	ctx context.Context,
	entries []CreateFooter,
) error {
	for _, entry := range entries {
		declared, err := f.extensions.DeclaresSubmit(ctx, entry.Ext, entry.Submit)
		if err != nil {
			return fmt.Errorf("submit %s of %s: %w", entry.Submit, entry.Ext, err)
		}
		if !declared {
			return fmt.Errorf("submit %s of %s: %w", entry.Submit, entry.Ext, ErrUndeclaredSubmit)
		}
	}
	return nil
}

func (f *Newthread) record(
	ctx context.Context,
	req CreateRequest,
) error {
	intent, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("intent: %w", err)
	}
	action := &call.Action{ID: domainoperation.ThreadCreate.String(), Target: req.ID, Values: intent}
	spec := fact.Spec{
		ID:      req.ID,
		Kind:    domainoperation.ThreadCreate,
		Label:   operationLabel,
		Subject: fact.Subject{Space: req.Space, Folder: req.Folder, Thread: domainthread.ID(req.ID)},
		Origin:  event.UserOrigin(),
		Intent:  &fact.Intent{Origin: event.UserOrigin(), Action: action},
	}
	if _, err := f.starter.Start(ctx, spec); err != nil {
		return fmt.Errorf("start operation: %w", err)
	}
	return nil
}

func (f *Newthread) begin(
	ctx context.Context,
	req CreateRequest,
	created agent.Thread,
) (
	agent.Thread,
	error,
) {
	immediate, err := f.startsAtOnce(ctx, req)
	if err != nil || !immediate {
		return created, err
	}
	started, err := f.threads.Start(ctx, req.ID)
	if err != nil && started.State == failedThread {
		return f.failUndelivered(ctx, started, err)
	}
	if err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: start: %w", req.ID, err)
	}
	if _, err := f.settler.Finish(ctx, req.ID); err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: finish: %w", req.ID, err)
	}
	return started, nil
}

func (f *Newthread) failUndelivered(
	ctx context.Context,
	thread agent.Thread,
	cause error,
) (
	agent.Thread,
	error,
) {
	if err := f.failer.Run(ctx, thread.ID, cause); err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: %w", thread.ID, errors.Join(cause, err))
	}
	return thread, nil
}

func (f *Newthread) startsAtOnce(
	ctx context.Context,
	req CreateRequest,
) (
	bool,
	error,
) {
	if len(req.Footer) > 0 {
		return false, nil
	}
	bareTerminal := req.Surface == agent.SurfaceTerminal && req.Prompt == ""
	if bareTerminal {
		return true, nil
	}
	owned, err := f.ownerDeclaresFooter(ctx, req)
	if err != nil {
		return false, fmt.Errorf("newthread: create %s: owner footer: %w", req.ID, err)
	}
	return !owned, nil
}

func (f *Newthread) ownerDeclaresFooter(
	ctx context.Context,
	req CreateRequest,
) (
	bool,
	error,
) {
	if req.Folder == "" {
		return false, nil
	}
	snapshot, err := f.folders.Tree(ctx, req.Space)
	if err != nil {
		return false, err
	}
	held, found := snapshot.Tree.Folder(req.Folder)
	if !found || held.Owner().IsUser() {
		return false, nil
	}
	return f.extensions.DeclaresFooter(ctx, extension.ID(held.Owner().String()))
}

func threadSpec(
	req CreateRequest,
) agent.ThreadSpec {
	return agent.ThreadSpec{
		ID:           req.ID,
		SpaceID:      req.Space,
		Folder:       req.Folder,
		ParentThread: req.ParentThread,
		Prompt:       req.Prompt,
		ProviderID:   req.Provider,
		Surface:      req.Surface,
	}
}
