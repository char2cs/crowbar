package notice

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/event"

	eventport "github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
)

type factFinding struct {
	emitter eventport.Emitter
	db      *sql.DB
}

func NewFacts(
	emitter eventport.Emitter,
	db *sql.DB,
) Facts {
	return &factFinding{emitter: emitter, db: db}
}

func (f *factFinding) MoveDue(
	ctx context.Context,
	spaceID string,
	payload Payload,
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("lifecycle: move due: encode: %w", err)
	}
	fact := event.Fact{Name: event.ThreadMoveDue, Target: payload.Thread, Space: spaceID, Payload: body}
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
