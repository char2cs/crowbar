package due

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type moving struct {
	ledger interface {
		Do(
			ctx context.Context,
			chatID string,
			decide func(modelledger.State) ([]modelledger.Row, error),
		) ([]modelledger.Row, modelledger.State, error)
		State(ctx context.Context, chatID string) (modelledger.State, error)
	}
	records interface {
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
	}
}

func (m moving) Find(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	move extension.DueMove,
	open bool,
	err error,
) {
	state, err := m.ledger.State(ctx, threadID)
	if err != nil {
		return extension.DueMove{}, false, fmt.Errorf("agent: due moves: find %s of %s: %w", requestID, threadID, err)
	}
	pending, ok := state.PendingMove()
	if !ok || pending.RequestID != requestID {
		return extension.DueMove{}, false, nil
	}
	move, err = dueMoveOf(threadID, pending)
	if err != nil {
		return extension.DueMove{}, false, fmt.Errorf("agent: due moves: find %s of %s: %w", requestID, threadID, err)
	}
	return move, true, nil
}

func (m moving) Park(
	ctx context.Context,
	threadID string,
	requestID string,
	note string,
) error {
	decide := func(
		state modelledger.State,
	) (
		[]modelledger.Row,
		error,
	) {
		return parkRows(state, requestID, note)
	}
	if _, _, err := m.ledger.Do(ctx, threadID, decide); err != nil {
		return fmt.Errorf("agent: due moves: park %s of %s: %w", requestID, threadID, err)
	}
	return nil
}

func (m moving) Waiting(
	ctx context.Context,
	space string,
	folder string,
) (
	waiting []extension.DueMove,
	err error,
) {
	records, err := m.records.ListBySpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("agent: due moves: waiting in %s: %w", space, err)
	}
	for _, found := range records {
		move, parked, err := m.parkedFor(ctx, found.ID, folder)
		if err != nil {
			return nil, err
		}
		if parked {
			waiting = append(waiting, move)
		}
	}
	return waiting, nil
}

func (m moving) parkedFor(
	ctx context.Context,
	threadID string,
	folder string,
) (
	move extension.DueMove,
	found bool,
	err error,
) {
	state, err := m.ledger.State(ctx, threadID)
	if err != nil {
		return extension.DueMove{}, false, fmt.Errorf("agent: due moves: state of %s: %w", threadID, err)
	}
	pending, ok := state.PendingMove()
	if !ok || !parkedAt(pending, folder) {
		return extension.DueMove{}, false, nil
	}
	move, err = dueMoveOf(threadID, pending)
	if err != nil {
		return extension.DueMove{}, false, fmt.Errorf("agent: due moves: parked move of %s: %w", threadID, err)
	}
	return move, true, nil
}

func parkRows(
	state modelledger.State,
	requestID string,
	note string,
) (
	[]modelledger.Row,
	error,
) {
	pending, ok := state.PendingMove()
	if !ok || !parkable(pending, requestID) {
		return nil, nil
	}
	pending.Parked, pending.Note, pending.Prepare = true, note, ""
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", pending)
	if err != nil {
		return nil, err
	}
	return []modelledger.Row{row}, nil
}

func parkedAt(
	move runner.Move,
	folder string,
) bool {
	return move.Parked && move.To == folder
}

func parkable(
	move runner.Move,
	requestID string,
) bool {
	asked := move.RequestID == requestID && move.Phase == runner.MoveRequested
	return asked && !move.Parked
}

func dueMoveOf(
	threadID string,
	move runner.Move,
) (
	due extension.DueMove,
	err error,
) {
	due = extension.DueMove{
		Thread:    threadID,
		RequestID: move.RequestID,
		Target:    move.To,
		Origin:    event.UserOrigin(),
		Values:    move.PrepareValues,
		Note:      move.Note,
		Parked:    move.Parked,
	}
	if move.Owner == "" {
		return due, nil
	}
	due.Owner, err = extension.NewID(move.Owner)
	return due, err
}
