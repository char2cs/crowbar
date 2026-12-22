package reconcile

import (
	"context"
	"errors"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type BootMoves struct {
	recovery BootMoveRecovery
	spaces   BootMoveSpaces
	folders  BootMoveFolders
	threads  BootMoveThreads
	records  interface {
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
}

func NewBootMoves(
	recovery BootMoveRecovery,
	spaces BootMoveSpaces,
	folders BootMoveFolders,
	threads BootMoveThreads,
	records interface {
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
) (
	m *BootMoves,
) {
	return &BootMoves{recovery: recovery, spaces: spaces, folders: folders, threads: threads, records: records}
}

func (m *BootMoves) Run(
	ctx context.Context,
) error {
	return errors.Join(
		m.reapply(ctx),
		m.reissue(ctx),
	)
}

func (m *BootMoves) reapply(
	ctx context.Context,
) error {
	if err := m.recovery.Run(ctx); err != nil {
		return fmt.Errorf("reconcile: moves: re-apply applying moves: %w", err)
	}
	return nil
}

const failedState = "failed"

func (m *BootMoves) reissue(
	ctx context.Context,
) error {
	spaces, err := m.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: moves: list spaces: %w", err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, m.reissueIn(ctx, held.ID))
	}
	return errors.Join(failures...)
}

func (m *BootMoves) reissueIn(
	ctx context.Context,
	spaceID string,
) error {
	snapshot, err := m.folders.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("reconcile: moves: read tree of %s: %w", spaceID, err)
	}
	var failures []error
	for _, owned := range snapshot.Tree.Folders() {
		if owned.Owner().IsUser() || owned.ForThread() == "" {
			continue
		}
		failures = append(failures, m.reissueFor(ctx, snapshot.Tree, owned))
	}
	return errors.Join(failures...)
}

func (m *BootMoves) reissueFor(
	ctx context.Context,
	tree tree.Tree,
	owned domainfolder.Folder,
) error {
	id := owned.ForThread().String()
	held, err := m.records.Get(ctx, id)
	if problem.CodeOf(err) == problem.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: moves: read thread %s: %w", id, err)
	}
	waiting := held.State == pendingState || held.State == failedState
	at, placed := tree.Placement(owned.ForThread())
	inOwner := placed && at.Folder == owned.ID
	if !waiting || inOwner {
		return nil
	}
	return m.move(ctx, id, owned.ID)
}

func (m *BootMoves) move(
	ctx context.Context,
	thread string,
	target string,
) error {
	requestID := fmt.Sprintf("boot/%s/%s", thread, target)
	ready, err := m.threads.Move(ctx, thread, ledgermove.Move{RequestID: requestID, To: target})
	if err != nil {
		return fmt.Errorf("reconcile: moves: move thread %s into %s: %w", thread, target, err)
	}
	if !ready {
		return nil
	}
	if err := m.threads.ApplyMove(ctx, thread, requestID, ""); err != nil {
		return fmt.Errorf("reconcile: moves: apply move of thread %s into %s: %w", thread, target, err)
	}
	return nil
}
