package newthread

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const submitsReturned = "newthread/submits"

type Start struct {
	folders  StartFolders
	reader   StartReader
	progress StartProgress
	settler  StartSettler
	threads  StartThreads
	failer   StartFailer
}

func NewStart(
	folders StartFolders,
	reader StartReader,
	progress StartProgress,
	settler StartSettler,
	threads StartThreads,
	failer StartFailer,
) *Start {
	return &Start{
		folders:  folders,
		reader:   reader,
		progress: progress,
		settler:  settler,
		threads:  threads,
		failer:   failer,
	}
}

func (s *Start) Run(
	ctx context.Context,
	in StartInput,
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

func (s *Start) Heard(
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

func (s *Start) advance(
	ctx context.Context,
	tree tree.Tree,
	thread string,
	folder string,
) (
	started bool,
	err error,
) {
	held, found := tree.Folder(folder)
	if !found {
		return false, fmt.Errorf("newthread: start %s: folder %s: %w", thread, folder, ErrUnknownFolder)
	}
	switch held.State.Kind {
	case domainfolder.StateReady:
		err = s.launch(ctx, thread)
		return err == nil, err
	case domainfolder.StateFailed:
		return false, s.failer.Run(ctx, thread, problem.New(problem.Conflict, held.State.Reason))
	case domainfolder.StateBusy:
		return false, nil
	}
	return false, nil
}

func (s *Start) launch(
	ctx context.Context,
	thread string,
) error {
	held, err := s.threads.Start(ctx, thread)
	if err != nil && held.State == failedThread {
		return fmt.Errorf("newthread: start %s: %w", thread, errors.Join(err, s.failer.Run(ctx, thread, err)))
	}
	if err != nil {
		return fmt.Errorf("newthread: start %s: %w", thread, err)
	}
	_, err = s.settler.Finish(ctx, thread)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("newthread: start %s: finish: %w", thread, err)
	}
	return nil
}

func waitingOn(
	op domainoperation.Operation,
	fact event.Fact,
	tree tree.Tree,
) bool {
	if !submitted(op) {
		return false
	}
	at, placed := tree.Placement(thread.ID(op.ID))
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
