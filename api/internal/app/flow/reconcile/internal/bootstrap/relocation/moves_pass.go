package relocation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type movesPass struct {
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

func New(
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
) BootMoves {
	return &movesPass{recovery: recovery, spaces: spaces, folders: folders, threads: threads, records: records}
}

func (m *movesPass) Run(
	ctx context.Context,
) error {
	return errors.Join(
		m.reapply(ctx),
		m.reissue(ctx),
	)
}

func (m *movesPass) reapply(
	ctx context.Context,
) error {
	if err := m.recovery.Run(ctx); err != nil {
		return fmt.Errorf("reconcile: moves: re-apply applying moves: %w", err)
	}
	return nil
}

func (m *movesPass) reissue(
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

func (m *movesPass) reissueIn(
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

func (m *movesPass) reissueFor(
	ctx context.Context,
	layout tree.Tree,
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
	at, placed := layout.Placement(owned.ForThread())
	inOwner := placed && at.Folder == owned.ID
	if inOwner || !takesIn(owned, held) {
		return nil
	}
	return m.move(ctx, id, owned.ID)
}

func takesIn(
	owned domainfolder.Folder,
	held agent.Thread,
) bool {
	switch held.State {
	case domainthread.PendingState:
		return owned.State.Kind != domainfolder.StateFailed
	case domainthread.FailedState:
		return owned.State.Kind == domainfolder.StateReady
	default:
		return false
	}
}

func (m *movesPass) move(
	ctx context.Context,
	threadID string,
	target string,
) error {
	requestID := fmt.Sprintf("boot/%s/%s", threadID, target)
	ready, err := m.threads.Move(ctx, threadID, ledgermove.Move{RequestID: requestID, To: target})
	if err != nil {
		return fmt.Errorf("reconcile: moves: move thread %s into %s: %w", threadID, target, err)
	}
	if !ready {
		return nil
	}
	err = m.threads.ApplyMove(ctx, threadID, requestID, "")
	if problem.Refused(err) {
		return m.turnBack(ctx, threadID, requestID, err)
	}
	if err != nil {
		return fmt.Errorf("reconcile: moves: apply move of thread %s into %s: %w", threadID, target, err)
	}
	return nil
}

func (m *movesPass) turnBack(
	ctx context.Context,
	threadID string,
	requestID string,
	cause error,
) error {
	if err := m.threads.FailMove(ctx, threadID, requestID, problem.Of(cause).Message); err != nil {
		return fmt.Errorf("reconcile: moves: close move %s of thread %s: %w", requestID, threadID, err)
	}
	slog.WarnContext(ctx, "reconcile: closed a move that can no longer be carried out", "thread", threadID, "move", requestID, "err", cause)
	return nil
}
