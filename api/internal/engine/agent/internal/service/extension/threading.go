package extension

import (
	"context"
	"encoding/json"
	"fmt"

	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type threading struct {
	reader interface {
		Get(ctx context.Context, id string) (record.Record, error)
		List(ctx context.Context, spaceID string) ([]record.Record, error)
		IsWorking(id domainthread.ID) bool
	}
	writer interface {
		Create(ctx context.Context, spec creator.Spec) (record.Record, error)
		Start(ctx context.Context, id string) (record.Record, error)
		Delete(ctx context.Context, id string) ([]string, error)
	}
	relocator interface {
		Move(ctx context.Context, id string, move runner.Move) (bool, error)
		ApplyMove(ctx context.Context, id, requestID, note string) error
	}
	runs interface {
		Send(ctx context.Context, threadID, text, requestID, providerID string, chosen *selection.Chat) (submission.Submission, error)
	}
	ledger interface {
		Summary(ctx context.Context, chatID string) (modelledger.Summary, error)
		Summaries(ctx context.Context, chatIDs []string) (map[string]modelledger.Summary, error)
	}
	folders placement.Threads
	owned   placement.Owned
}

func (e threading) Get(
	ctx context.Context,
	id domainthread.ID,
) (
	threadview.Info,
	error,
) {
	found, err := e.reader.Get(ctx, id.String())
	if err != nil {
		return threadview.Info{}, fmt.Errorf("agent: extension threads: get %s: %w", id, err)
	}
	return e.info(ctx, found)
}

func (e threading) InSpace(
	ctx context.Context,
	space string,
) (
	infos []threadview.Info,
	err error,
) {
	found, err := e.reader.List(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("agent: extension threads: in space %s: %w", space, err)
	}
	folders, err := e.folders.FoldersIn(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("agent: extension threads: in space %s: folders: %w", space, err)
	}
	ids := make([]string, 0, len(found))
	for _, one := range found {
		ids = append(ids, one.ID)
	}
	held, err := e.ledger.Summaries(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("agent: extension threads: in space %s: ledger: %w", space, err)
	}
	infos = make([]threadview.Info, 0, len(found))
	for _, one := range found {
		info, err := e.told(ctx, one, folders[domainthread.ID(one.ID)], held[one.ID])
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func (e threading) List(
	ctx context.Context,
	owner extension.ID,
	space string,
	key folder.Key,
) (
	infos []threadview.Info,
	err error,
) {
	ids, err := e.folders.ThreadsIn(ctx, owner, space, key)
	if err != nil {
		return nil, fmt.Errorf("agent: extension threads: list %s in %s: %w", owner, key, err)
	}
	infos = make([]threadview.Info, 0, len(ids))
	for _, id := range ids {
		info, err := e.Get(ctx, id)
		if admission.NotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func (e threading) Create(
	ctx context.Context,
	owner extension.ID,
	spec threadview.Spec,
) (
	domainthread.ID,
	error,
) {
	target, err := e.owned.FolderID(ctx, owner, spec.SpaceID, spec.Folder)
	if err != nil {
		return "", fmt.Errorf("agent: extension threads: create for %s: %w", owner, err)
	}
	id := uuid.NewString()
	created := creator.Spec{
		ID:         id,
		SpaceID:    spec.SpaceID,
		Folder:     target,
		Prompt:     spec.Prompt,
		ProviderID: spec.Provider,
		CreatedBy:  owner.String(),
	}
	if _, err = e.writer.Create(ctx, created); err != nil {
		return "", fmt.Errorf("agent: extension threads: create for %s: %w", owner, err)
	}
	if _, err = e.writer.Start(ctx, id); err != nil {
		return "", fmt.Errorf("agent: extension threads: start %s: %w", id, err)
	}
	return domainthread.ID(id), nil
}

func (e threading) Post(
	ctx context.Context,
	id domainthread.ID,
	text string,
) error {
	if _, err := e.runs.Send(ctx, id.String(), text, uuid.NewString(), "", nil); err != nil {
		return fmt.Errorf("agent: extension threads: post to %s: %w", id, err)
	}
	return nil
}

func (e threading) moveTarget(
	ctx context.Context,
	owner extension.ID,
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

func (e threading) Move(
	ctx context.Context,
	owner extension.ID,
	id domainthread.ID,
	key folder.Key,
	prepare string,
	prepareValues json.RawMessage,
) error {
	found, err := e.reader.Get(ctx, id.String())
	if err != nil {
		return fmt.Errorf("agent: extension threads: move %s: %w", id, err)
	}
	target, err := e.moveTarget(ctx, owner, found.SpaceID, key, prepare)
	if err != nil {
		return fmt.Errorf("agent: extension threads: move %s: %w", id, err)
	}
	move := runner.Move{
		RequestID:     uuid.NewString(),
		To:            target,
		ToKey:         toKey(key, prepare),
		Prepare:       prepare,
		PrepareValues: string(prepareValues),
		Owner:         owner.String(),
	}
	ready, err := e.relocator.Move(ctx, id.String(), move)
	if err != nil {
		return fmt.Errorf("agent: extension threads: move %s: %w", id, err)
	}
	if !ready || prepare != "" {
		return nil
	}
	if err = e.relocator.ApplyMove(ctx, id.String(), move.RequestID, ""); err != nil {
		return fmt.Errorf("agent: extension threads: apply move of %s: %w", id, err)
	}
	return nil
}

func (e threading) Delete(
	ctx context.Context,
	id domainthread.ID,
) (
	taken []string,
	err error,
) {
	if taken, err = e.writer.Delete(ctx, id.String()); err != nil {
		return nil, fmt.Errorf("agent: extension threads: delete %s: %w", id, err)
	}
	return taken, nil
}

func (e threading) info(
	ctx context.Context,
	found record.Record,
) (
	threadview.Info,
	error,
) {
	folderID, err := e.folders.FolderOf(ctx, domainthread.ID(found.ID))
	if err != nil {
		return threadview.Info{}, fmt.Errorf("agent: extension threads: folder of %s: %w", found.ID, err)
	}
	held, err := e.ledger.Summary(ctx, found.ID)
	if err != nil {
		return threadview.Info{}, fmt.Errorf("agent: extension threads: ledger of %s: %w", found.ID, err)
	}
	return e.told(ctx, found, folderID, held)
}

func (e threading) told(
	ctx context.Context,
	found record.Record,
	folderID string,
	held modelledger.Summary,
) (
	threadview.Info,
	error,
) {
	pending, err := e.pendingKey(ctx, held.PendingMove)
	if err != nil {
		return threadview.Info{}, fmt.Errorf("agent: extension threads: pending move of %s: %w", found.ID, err)
	}
	return threadview.Info{
		ID:           domainthread.ID(found.ID),
		SpaceID:      found.SpaceID,
		FolderID:     folderID,
		Title:        found.Title,
		Provider:     found.ProviderID,
		CreatedBy:    extension.ID(found.CreatedBy),
		CreatedAt:    found.CreatedAt,
		LiveRunnerID: held.LiveRunnerID,
		State:        e.state(found),
		LastTurn:     lastTurn(held),
		PendingMove:  pending,
		MovingTo:     movingTo(held.PendingMove),
		MoveFailed:   held.MoveFailed,
		Asking:       held.Asking,
	}, nil
}

func (e threading) pendingKey(
	ctx context.Context,
	move *runner.Move,
) (
	folder.Key,
	error,
) {
	if move == nil {
		return "", nil
	}
	if move.ToKey != "" {
		return folder.Key(move.ToKey), nil
	}
	key, err := e.owned.KeyOf(ctx, move.To)
	if admission.NotFound(err) {
		return "", nil
	}
	return key, err
}

func movingTo(
	move *runner.Move,
) *folder.Placement {
	if move == nil {
		return nil
	}
	return new(move.Placement())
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

func (e threading) state(
	found record.Record,
) threadview.State {
	stored := record.StateOf(found)
	if stored == record.StateReady && e.reader.IsWorking(domainthread.ID(found.ID)) {
		return threadview.Running
	}
	return threadview.State(stored)
}

func lastTurn(
	held modelledger.Summary,
) *threadview.Turn {
	if held.LastTurn == nil {
		return nil
	}
	return &threadview.Turn{ID: held.LastTurn.ID, Status: turnStatus(held.LastTurn.Status), Text: held.Reply}
}

func turnStatus(
	status ledgerturn.Status,
) threadview.TurnStatus {
	switch status {
	case prompt.TurnStatusDone:
		return threadview.TurnDone
	case ledgerturn.StatusFailed:
		return threadview.TurnFailed
	case prompt.TurnStatusInterrupted:
		return threadview.TurnCancelled
	case ledgerturn.StatusPending, ledgerturn.StatusRunning:
		return threadview.TurnRunning
	}
	return threadview.TurnRunning
}
