package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const originSeparator = ":"

type DueMoves struct {
	ledger  port.Ledger
	records *thread.RecordStore
}

func newDueMoves(
	ports Ports,
	stage *stages,
) *DueMoves {
	return &DueMoves{ledger: ports.Ledger, records: stage.records}
}

func (d *DueMoves) Find(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	move domain.DueMove,
	open bool,
	err error,
) {
	state, err := d.ledger.State(ctx, threadID)
	if err != nil {
		return domain.DueMove{}, false, fmt.Errorf("agent: due moves: find %s of %s: %w", requestID, threadID, err)
	}
	pending, ok := state.PendingMove()
	if !ok || pending.RequestID != requestID {
		return domain.DueMove{}, false, nil
	}
	move, err = dueMoveOf(threadID, pending)
	if err != nil {
		return domain.DueMove{}, false, fmt.Errorf("agent: due moves: find %s of %s: %w", requestID, threadID, err)
	}
	return move, true, nil
}

func (d *DueMoves) Park(
	ctx context.Context,
	threadID string,
	requestID string,
	note string,
) error {
	decide := func(
		state ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return parkRows(state, requestID, note)
	}
	if _, _, err := d.ledger.Do(ctx, threadID, decide); err != nil {
		return fmt.Errorf("agent: due moves: park %s of %s: %w", requestID, threadID, err)
	}
	return nil
}

func (d *DueMoves) Waiting(
	ctx context.Context,
	space string,
	folder string,
) (
	waiting []domain.DueMove,
	err error,
) {
	records, err := d.records.ListBySpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("agent: due moves: waiting in %s: %w", space, err)
	}
	for _, record := range records {
		move, found, err := d.parkedFor(ctx, record.ID, folder)
		if err != nil {
			return nil, err
		}
		if found {
			waiting = append(waiting, move)
		}
	}
	return waiting, nil
}

func (d *DueMoves) parkedFor(
	ctx context.Context,
	threadID string,
	folder string,
) (
	move domain.DueMove,
	found bool,
	err error,
) {
	state, err := d.ledger.State(ctx, threadID)
	if err != nil {
		return domain.DueMove{}, false, fmt.Errorf("agent: due moves: state of %s: %w", threadID, err)
	}
	pending, ok := state.PendingMove()
	if !ok || !parkedAt(pending, folder) {
		return domain.DueMove{}, false, nil
	}
	move, err = dueMoveOf(threadID, pending)
	if err != nil {
		return domain.DueMove{}, false, fmt.Errorf("agent: due moves: parked move of %s: %w", threadID, err)
	}
	return move, true, nil
}

func parkRows(
	state ledger.State,
	requestID string,
	note string,
) (
	[]ledger.Row,
	error,
) {
	pending, ok := state.PendingMove()
	if !ok || !parkable(pending, requestID) {
		return nil, nil
	}
	pending.Parked, pending.Note, pending.Prepare = true, note, ""
	row, err := ledger.NewRow(ledger.KindMove, "", "", pending)
	if err != nil {
		return nil, err
	}
	return []ledger.Row{row}, nil
}

func parkedAt(
	move ledger.Move,
	folder string,
) bool {
	return move.Parked && move.To == folder
}

func parkable(
	move ledger.Move,
	requestID string,
) bool {
	asked := move.RequestID == requestID && move.Phase == ledger.MoveRequested
	return asked && !move.Parked
}

func dueMoveOf(
	threadID string,
	move ledger.Move,
) (
	due domain.DueMove,
	err error,
) {
	origin, err := originOf(move.PrepareOrigin)
	if err != nil {
		return domain.DueMove{}, err
	}
	due = domain.DueMove{
		Thread:    threadID,
		RequestID: move.RequestID,
		Target:    move.To,
		Origin:    origin,
		Values:    move.PrepareValues,
		Note:      move.Note,
		Parked:    move.Parked,
	}
	if move.Owner == "" {
		return due, nil
	}
	due.Owner, err = domain.NewExtensionID(move.Owner)
	return due, err
}

func originOf(
	raw string,
) (
	domain.Origin,
	error,
) {
	if raw == "" {
		return domain.UserOrigin(), nil
	}
	kind, name, _ := strings.Cut(raw, originSeparator)
	return domain.NewOrigin(kind, name)
}
