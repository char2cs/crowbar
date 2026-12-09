package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type DueEmit struct {
	records   SpawnRecords
	announcer DueAnnouncer
}

func NewDueEmit(
	records SpawnRecords,
	announcer DueAnnouncer,
) *DueEmit {
	return &DueEmit{records: records, announcer: announcer}
}

func (d *DueEmit) Emit(
	ctx context.Context,
	threadID string,
	move transcript.AliasLedgerMove,
	prepare string,
) error {
	record, err := d.records.Get(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: move due %s: %w", threadID, err)
	}
	payload := DuePayload{Thread: threadID, Move: move.RequestID, Prepare: prepare}
	if err = d.announcer.MoveDue(ctx, record.SpaceID, payload); err != nil {
		return fmt.Errorf("lifecycle: move due %s: %w", threadID, err)
	}
	return nil
}
