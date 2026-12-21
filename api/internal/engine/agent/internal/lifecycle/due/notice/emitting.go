package notice

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
)

type emitting struct {
	records spawnport.SpawnRecords
	moveDue func(ctx context.Context, spaceID string, payload Payload) error
}

func NewEmit(
	records spawnport.SpawnRecords,
	moveDue func(ctx context.Context, spaceID string, payload Payload) error,
) Emit {
	return &emitting{records: records, moveDue: moveDue}
}

func (d *emitting) Emit(
	ctx context.Context,
	threadID string,
	move runner.Move,
	prepare string,
) error {
	record, err := d.records.Get(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: move due %s: %w", threadID, err)
	}
	payload := Payload{Thread: threadID, Move: move.RequestID, Prepare: prepare}
	if err = d.moveDue(ctx, record.SpaceID, payload); err != nil {
		return fmt.Errorf("lifecycle: move due %s: %w", threadID, err)
	}
	return nil
}
