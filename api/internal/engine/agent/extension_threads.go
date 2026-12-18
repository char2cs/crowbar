package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ExtensionThreads struct {
	threads *Threads
	runs    *Runs
	ledger  port.Ledger
	folders port.ThreadFolders
	owned   port.OwnedFolders
}

func newExtensionThreads(
	ports Ports,
	threads *Threads,
	runs *Runs,
) *ExtensionThreads {
	return &ExtensionThreads{
		threads: threads,
		runs:    runs,
		ledger:  ports.Ledger,
		folders: ports.ThreadFolders,
		owned:   ports.OwnedFolders,
	}
}

func (e *ExtensionThreads) Get(
	ctx context.Context,
	id domain.ThreadID,
) (
	folder.ThreadInfo,
	error,
) {
	record, err := e.threads.Get(ctx, id.String())
	if err != nil {
		return folder.ThreadInfo{}, fmt.Errorf("agent: extension threads: get %s: %w", id, err)
	}
	return e.info(ctx, record)
}

func (e *ExtensionThreads) List(
	ctx context.Context,
	owner domain.ExtensionID,
	space string,
	key folder.Key,
) (
	infos []folder.ThreadInfo,
	err error,
) {
	ids, err := e.folders.ThreadsIn(ctx, owner, space, key)
	if err != nil {
		return nil, fmt.Errorf("agent: extension threads: list %s in %s: %w", owner, key, err)
	}
	infos = make([]folder.ThreadInfo, 0, len(ids))
	for _, id := range ids {
		info, err := e.Get(ctx, id)
		if transcript.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func (e *ExtensionThreads) Create(
	ctx context.Context,
	owner domain.ExtensionID,
	spec folder.ThreadSpec,
) (
	domain.ThreadID,
	error,
) {
	target, err := e.owned.FolderID(ctx, owner, spec.SpaceID, spec.Folder)
	if err != nil {
		return "", fmt.Errorf("agent: extension threads: create for %s: %w", owner, err)
	}
	id := uuid.NewString()
	created := ThreadSpec{ID: id, SpaceID: spec.SpaceID, Folder: target, Prompt: spec.Prompt, ProviderID: spec.Provider}
	if _, err = e.threads.Create(ctx, created); err != nil {
		return "", fmt.Errorf("agent: extension threads: create for %s: %w", owner, err)
	}
	if _, err = e.threads.Start(ctx, id); err != nil {
		return "", fmt.Errorf("agent: extension threads: start %s: %w", id, err)
	}
	return domain.ThreadID(id), nil
}

func (e *ExtensionThreads) Post(
	ctx context.Context,
	id domain.ThreadID,
	text string,
) error {
	if _, err := e.runs.Send(ctx, id.String(), text, uuid.NewString(), "", nil); err != nil {
		return fmt.Errorf("agent: extension threads: post to %s: %w", id, err)
	}
	return nil
}

func (e *ExtensionThreads) moveTarget(
	ctx context.Context,
	owner domain.ExtensionID,
	spaceID string,
	key folder.Key,
	prepare string,
) (
	string,
	error,
) {
	if prepare != "" {
		return e.owned.TargetID(ctx, owner, spaceID, key)
	}
	return e.owned.FolderID(ctx, owner, spaceID, key)
}

func (e *ExtensionThreads) Move(
	ctx context.Context,
	owner domain.ExtensionID,
	id domain.ThreadID,
	key folder.Key,
	prepare string,
	prepareValues json.RawMessage,
) error {
	record, err := e.threads.Get(ctx, id.String())
	if err != nil {
		return fmt.Errorf("agent: extension threads: move %s: %w", id, err)
	}
	target, err := e.moveTarget(ctx, owner, record.SpaceID, key, prepare)
	if err != nil {
		return fmt.Errorf("agent: extension threads: move %s: %w", id, err)
	}
	move := ledger.Move{
		RequestID:     uuid.NewString(),
		To:            target,
		ToKey:         toKey(key, prepare),
		Prepare:       prepare,
		PrepareValues: string(prepareValues),
		Owner:         owner.String(),
	}
	ready, err := e.threads.Move(ctx, id.String(), move)
	if err != nil {
		return fmt.Errorf("agent: extension threads: move %s: %w", id, err)
	}
	if !ready || prepare != "" {
		return nil
	}
	if err = e.threads.ApplyMove(ctx, id.String(), move.RequestID, ""); err != nil {
		return fmt.Errorf("agent: extension threads: apply move of %s: %w", id, err)
	}
	return nil
}

func (e *ExtensionThreads) Delete(
	ctx context.Context,
	id domain.ThreadID,
) error {
	if _, err := e.threads.Delete(ctx, id.String()); err != nil {
		return fmt.Errorf("agent: extension threads: delete %s: %w", id, err)
	}
	return nil
}

func (e *ExtensionThreads) info(
	ctx context.Context,
	record threadrecord.Record,
) (
	folder.ThreadInfo,
	error,
) {
	state, err := e.threads.thread.State(ctx, record.ID)
	if err != nil {
		return folder.ThreadInfo{}, fmt.Errorf("agent: extension threads: state of %s: %w", record.ID, err)
	}
	folderID, err := e.folders.FolderOf(ctx, domain.ThreadID(record.ID))
	if err != nil {
		return folder.ThreadInfo{}, fmt.Errorf("agent: extension threads: folder of %s: %w", record.ID, err)
	}
	held, err := e.ledger.State(ctx, record.ID)
	if err != nil {
		return folder.ThreadInfo{}, fmt.Errorf("agent: extension threads: ledger of %s: %w", record.ID, err)
	}
	pending, err := e.pendingKey(ctx, held)
	if err != nil {
		return folder.ThreadInfo{}, fmt.Errorf("agent: extension threads: pending move of %s: %w", record.ID, err)
	}
	failed, _ := held.FailedMove()
	return folder.ThreadInfo{
		ID:          domain.ThreadID(record.ID),
		SpaceID:     record.SpaceID,
		FolderID:    folderID,
		Title:       record.Title,
		Provider:    record.ProviderID,
		State:       folder.ThreadState(state),
		LastTurn:    lastTurn(held),
		PendingMove: pending,
		MoveFailed:  failed.Reason,
	}, nil
}

func (e *ExtensionThreads) pendingKey(
	ctx context.Context,
	held ledger.State,
) (
	folder.Key,
	error,
) {
	move, pending := held.PendingMove()
	if !pending {
		return "", nil
	}
	if move.ToKey != "" {
		return folder.Key(move.ToKey), nil
	}
	return e.owned.KeyOf(ctx, move.To)
}

func toKey(
	key folder.Key,
	prepare string,
) string {
	if prepare == "" {
		return ""
	}
	return string(key)
}

func lastTurn(
	held ledger.State,
) *folder.TurnInfo {
	turn, found := held.LastTurn()
	if !found {
		return nil
	}
	_, text, _ := held.Reply(turn.ID)
	return &folder.TurnInfo{ID: turn.ID, Status: turnStatus(turn.Status), Text: text}
}

func turnStatus(
	status ledger.TurnStatus,
) folder.TurnStatus {
	switch status {
	case ledger.TurnStatusDone:
		return folder.TurnDone
	case ledger.TurnStatusFailed:
		return folder.TurnFailed
	case ledger.TurnStatusInterrupted:
		return folder.TurnCancelled
	case ledger.TurnStatusPending, ledger.TurnStatusRunning:
		return folder.TurnRunning
	}
	return folder.TurnRunning
}
