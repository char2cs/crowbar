package lifecycle

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type DueFacts struct {
	emitter port.Emitter
	db      *sql.DB
}

func NewDueFacts(
	emitter port.Emitter,
	db *sql.DB,
) *DueFacts {
	return &DueFacts{emitter: emitter, db: db}
}

func (f *DueFacts) MoveDue(
	ctx context.Context,
	spaceID string,
	payload DuePayload,
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("lifecycle: move due: encode: %w", err)
	}
	fact := model.EventFact{Name: model.EventThreadMoveDue, Target: payload.Thread, Space: spaceID, Payload: body}
	tx, err := f.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("lifecycle: move due: begin: %w", err)
	}
	if err = f.emitter.Emit(ctx, tx, fact); err != nil {
		return errors.Join(fmt.Errorf("lifecycle: move due: emit: %w", err), tx.Rollback())
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("lifecycle: move due: commit: %w", err)
	}
	return nil
}
