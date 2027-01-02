package creation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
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

var ErrUndeclaredSubmit = problem.New(problem.InvalidArgument, "newthread: footer submit is not declared by its extension")

type create struct {
	threads port.CreateThreads
	opener  interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Start(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	starter    port.CreateStarter
	settler    port.CreateSettler
	folders    port.CreateFolders
	extensions port.CreateExtensions
	failer     port.CreateFailer
	attempts   input.Attempts
}

func New(
	threads port.CreateThreads,
	opener interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Start(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
	starter port.CreateStarter,
	settler port.CreateSettler,
	folders port.CreateFolders,
	extensions port.CreateExtensions,
	failer port.CreateFailer,
	attempts input.Attempts,
) Creator {
	return &create{
		threads:    threads,
		opener:     opener,
		starter:    starter,
		settler:    settler,
		folders:    folders,
		extensions: extensions,
		failer:     failer,
		attempts:   attempts,
	}
}

func (f *create) Create(
	ctx context.Context,
	req request.Request,
) (
	agent.Thread,
	error,
) {
	existing, err := f.threads.Get(ctx, req.ID)
	if err == nil {
		return existing, requireSameMessage(existing, req)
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
	created, err := f.opener.Create(ctx, threadSpec(req))
	if err != nil {
		return agent.Thread{}, fmt.Errorf("newthread: create %s: %w", req.ID, f.refuse(ctx, req.ID, err))
	}
	thread, err := f.begin(ctx, req, created)
	if err == nil {
		return thread, nil
	}
	failure := f.failer.Run(ctx, req.ID, input.FirstAttempt, err)
	if failure == nil && thread.State == domainthread.FailedState {
		return thread, nil
	}
	return agent.Thread{}, errors.Join(fmt.Errorf("newthread: create %s: %w", req.ID, err), failure)
}

func requireSameMessage(
	existing agent.Thread,
	req request.Request,
) error {
	isNamed := req.PromptID != "" && existing.PromptID != ""
	if isNamed && req.PromptID != existing.PromptID {
		return fmt.Errorf("newthread: create %s: %w", req.ID, agent.ErrRequestIDInUse)
	}
	return nil
}

func (f *create) requireDeclared(
	ctx context.Context,
	entries []request.Footer,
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

func (f *create) record(
	ctx context.Context,
	req request.Request,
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

func (f *create) refuse(
	ctx context.Context,
	id string,
	cause error,
) error {
	if !problem.Refused(cause) {
		return cause
	}
	_, err := f.settler.Reject(ctx, id, cause)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return errors.Join(cause, fmt.Errorf("close operation: %w", err))
	}
	return cause
}

func (f *create) begin(
	ctx context.Context,
	req request.Request,
	created agent.Thread,
) (
	agent.Thread,
	error,
) {
	immediate, err := f.startsAtOnce(ctx, req)
	if err != nil || !immediate {
		return created, err
	}
	started, err := f.opener.Start(ctx, req.ID)
	if errors.Is(err, agent.ErrThreadStarted) {
		return started, nil
	}
	if err != nil {
		return started, err
	}
	err = f.attempts.During(ctx, req.ID, input.FirstAttempt, func() error {
		_, err := f.settler.Finish(ctx, req.ID)
		return err
	})
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return agent.Thread{}, fmt.Errorf("finish: %w", err)
	}
	return started, nil
}

func (f *create) startsAtOnce(
	ctx context.Context,
	req request.Request,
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

func (f *create) ownerDeclaresFooter(
	ctx context.Context,
	req request.Request,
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
	req request.Request,
) agent.ThreadSpec {
	return agent.ThreadSpec{
		ID:              req.ID,
		SpaceID:         req.Space,
		Folder:          req.Folder,
		ParentThread:    req.ParentThread,
		Prompt:          req.Prompt,
		PromptID:        req.PromptID,
		ProviderID:      req.Provider,
		Model:           req.Model,
		Effort:          req.Effort,
		PermissionLevel: req.PermissionLevel,
		Surface:         req.Surface,
	}
}
