package launch

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const submitsReturned = "newthread/submits"

type start struct {
	folders  port.StartFolders
	reader   port.StartReader
	progress port.StartProgress
	settler  port.StartSettler
	threads  port.StartThreads
	failer   port.StartFailer
	attempts input.Attempts
}

func New(
	folders port.StartFolders,
	reader port.StartReader,
	progress port.StartProgress,
	settler port.StartSettler,
	threads port.StartThreads,
	failer port.StartFailer,
	attempts input.Attempts,
) Starter {
	return &start{
		folders:  folders,
		reader:   reader,
		progress: progress,
		settler:  settler,
		threads:  threads,
		failer:   failer,
		attempts: attempts,
	}
}

func (s *start) Run(
	ctx context.Context,
	in input.Launch,
) (
	started bool,
	err error,
) {
	item := domainoperation.Item{ID: submitsReturned, Label: "Footer submits", State: domainoperation.Succeeded}
	err = s.attempts.During(ctx, in.Thread, in.Attempt, func() error {
		_, err := s.progress.Progress(ctx, in.Thread, item)
		return err
	})
	if errors.Is(err, problem.ErrConflict) {
		return false, s.requireSucceeded(ctx, in.Thread, err)
	}
	if err != nil {
		return false, fmt.Errorf("newthread: start %s: record submits: %w", in.Thread, err)
	}
	return s.advance(ctx, in)
}

func (s *start) requireSucceeded(
	ctx context.Context,
	subject string,
	closed error,
) error {
	op, err := s.reader.Get(ctx, subject)
	if err != nil {
		return fmt.Errorf("newthread: start %s: read operation: %w", subject, errors.Join(closed, err))
	}
	if op != nil && op.State == domainoperation.Succeeded {
		return nil
	}
	return fmt.Errorf("newthread: start %s: record submits: %w", subject, closed)
}

func (s *start) Heard(
	ctx context.Context,
	fact event.Fact,
) error {
	if fact.Name != event.FolderChanged {
		return nil
	}
	operations, err := s.reader.Open(ctx, domainoperation.ThreadCreate, fact.Space)
	if err != nil {
		return fmt.Errorf("newthread: start: list operations: %w", err)
	}
	var failures []error
	for _, op := range operations {
		if !submitted(op) {
			continue
		}
		at, placed, err := s.folders.PlacedFolder(ctx, thread.ID(op.ID))
		if err != nil {
			return fmt.Errorf("newthread: start: placement of %s: %w", op.ID, err)
		}
		if placed && at == fact.Target {
			failures = append(failures, s.resume(ctx, input.Launch{Space: fact.Space, Thread: op.ID, Folder: fact.Target, Attempt: op.Attempt}))
		}
	}
	return errors.Join(failures...)
}

func (s *start) Restore(
	ctx context.Context,
	op domainoperation.Operation,
	held agent.Thread,
) (
	started bool,
	err error,
) {
	onlyToStart := held.State == thread.PendingState && held.Prompt == "" && submitted(op)
	if !onlyToStart {
		return false, nil
	}
	ready, err := s.standsReady(ctx, op.Space, thread.ID(held.ID))
	if err != nil || !ready {
		return false, err
	}
	_, err = s.threads.Start(ctx, held.ID)
	if err != nil && !errors.Is(err, agent.ErrThreadStarted) {
		return false, fmt.Errorf("newthread: restore %s: %w", held.ID, err)
	}
	return true, nil
}

func (s *start) standsReady(
	ctx context.Context,
	space string,
	subject thread.ID,
) (
	bool,
	error,
) {
	at, placed, err := s.folders.PlacedFolder(ctx, subject)
	if err != nil {
		return false, fmt.Errorf("newthread: restore %s: placement: %w", subject, err)
	}
	if !placed || at == "" {
		return placed, nil
	}
	held, found, err := s.folders.Folder(ctx, space, at)
	if err != nil {
		return false, fmt.Errorf("newthread: restore %s: read folder %s: %w", subject, at, err)
	}
	return found && held.State.Kind == domainfolder.StateReady, nil
}

func (s *start) resume(
	ctx context.Context,
	in input.Launch,
) error {
	if _, err := s.advance(ctx, in); err != nil {
		return errors.Join(err, s.failer.Run(ctx, in.Thread, in.Attempt, err))
	}
	return nil
}

func (s *start) launched(
	ctx context.Context,
	in input.Launch,
) (
	started bool,
	err error,
) {
	err = s.launch(ctx, in)
	return err == nil, err
}

func (s *start) advance(
	ctx context.Context,
	in input.Launch,
) (
	started bool,
	err error,
) {
	space, subject, folder := in.Space, in.Thread, in.Folder
	if folder == "" {
		return s.launched(ctx, in)
	}
	held, found, err := s.folders.Folder(ctx, space, folder)
	if err != nil {
		return false, fmt.Errorf("newthread: start %s: read folder %s: %w", subject, folder, err)
	}
	if !found {
		return false, fmt.Errorf("newthread: start %s: folder %s: %w", subject, folder, request.ErrUnknownFolder)
	}
	switch held.State.Kind {
	case domainfolder.StateReady:
		return s.launched(ctx, in)
	case domainfolder.StateFailed:
		return false, problem.New(problem.Conflict, held.State.Reason)
	case domainfolder.StateBusy:
		return false, nil
	}
	return false, nil
}

func (s *start) launch(
	ctx context.Context,
	in input.Launch,
) error {
	subject := in.Thread
	_, err := s.threads.Start(ctx, subject)
	if errors.Is(err, agent.ErrThreadStarted) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("newthread: start %s: %w", subject, err)
	}
	err = s.attempts.During(ctx, subject, in.Attempt, func() error {
		_, err := s.settler.Finish(ctx, subject)
		return err
	})
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("newthread: start %s: finish: %w", subject, err)
	}
	return nil
}

func submitted(
	op domainoperation.Operation,
) bool {
	for _, item := range op.Items {
		if item.ID == submitsReturned && item.State == domainoperation.Succeeded {
			return true
		}
	}
	return false
}
