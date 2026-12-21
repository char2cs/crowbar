package due

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
)

type Emit interface {
	Emit(
		ctx context.Context,
		threadID string,
		move runner.Move,
		prepare string,
	) error
}

type emit struct {
	records   spawnport.SpawnRecords
	announcer Announcer
}

func NewEmit(
	records spawnport.SpawnRecords,
	announcer Announcer,
) Emit {
	return &emit{records: records, announcer: announcer}
}

func (d *emit) Emit(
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
	if err = d.announcer.MoveDue(ctx, record.SpaceID, payload); err != nil {
		return fmt.Errorf("lifecycle: move due %s: %w", threadID, err)
	}
	return nil
}
