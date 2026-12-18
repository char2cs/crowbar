package due

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Facts struct {
	emitter port.Emitter
	db      *sql.DB
}

func NewFacts(
	emitter port.Emitter,
	db *sql.DB,
) *Facts {
	return &Facts{emitter: emitter, db: db}
}

func (f *Facts) MoveDue(
	ctx context.Context,
	spaceID string,
	payload Payload,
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
