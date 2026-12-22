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
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const submitsReturned = "newthread/submits"

type start struct {
	folders  port.StartFolders
	reader   port.StartReader
	progress port.StartProgress
	settler  port.StartSettler
	threads  port.StartThreads
	failer   port.StartFailer
}

func New(
	folders port.StartFolders,
	reader port.StartReader,
	progress port.StartProgress,
	settler port.StartSettler,
	threads port.StartThreads,
	failer port.StartFailer,
) Starter {
	return &start{
		folders:  folders,
		reader:   reader,
		progress: progress,
		settler:  settler,
		threads:  threads,
		failer:   failer,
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
	if _, err := s.progress.Progress(ctx, in.Thread, item); err != nil {
		return false, fmt.Errorf("newthread: start %s: record submits: %w", in.Thread, err)
	}
	snapshot, err := s.folders.Tree(ctx, in.Space)
	if err != nil {
		return false, fmt.Errorf("newthread: start %s: read tree: %w", in.Thread, err)
	}
	return s.advance(ctx, snapshot.Tree, in.Thread, in.Folder)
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
	if len(operations) == 0 {
		return nil
	}
	snapshot, err := s.folders.Tree(ctx, fact.Space)
	if err != nil {
		return fmt.Errorf("newthread: start: read tree: %w", err)
	}
	var failures []error
	for _, op := range operations {
		if waitingOn(op, fact, snapshot.Tree) {
			_, err := s.advance(ctx, snapshot.Tree, op.ID, fact.Target)
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (s *start) advance(
	ctx context.Context,
	layout tree.Tree,
	subject string,
	folder string,
) (
	started bool,
	err error,
) {
	held, found := layout.Folder(folder)
	if !found {
		return false, fmt.Errorf("newthread: start %s: folder %s: %w", subject, folder, request.ErrUnknownFolder)
	}
	switch held.State.Kind {
	case domainfolder.StateReady:
		err = s.launch(ctx, subject)
		return err == nil, err
	case domainfolder.StateFailed:
		return false, s.failer.Run(ctx, subject, problem.New(problem.Conflict, held.State.Reason))
	case domainfolder.StateBusy:
		return false, nil
	}
	return false, nil
}

func (s *start) launch(
	ctx context.Context,
	subject string,
) error {
	held, err := s.threads.Start(ctx, subject)
	if err != nil && held.State == request.FailedThread {
		return fmt.Errorf("newthread: start %s: %w", subject, errors.Join(err, s.failer.Run(ctx, subject, err)))
	}
	if err != nil {
		return fmt.Errorf("newthread: start %s: %w", subject, err)
	}
	_, err = s.settler.Finish(ctx, subject)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("newthread: start %s: finish: %w", subject, err)
	}
	return nil
}

func waitingOn(
	op domainoperation.Operation,
	fact event.Fact,
	layout tree.Tree,
) bool {
	if !submitted(op) {
		return false
	}
	at, placed := layout.Placement(thread.ID(op.ID))
	return placed && at.Folder == fact.Target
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
