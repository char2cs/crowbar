package ledger

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type fact struct {
	ID      string          `json:"id"`
	Name    event.Name      `json:"name"`
	Target  string          `json:"target"`
	Space   string          `json:"space"`
	Payload json.RawMessage `json:"payload"`
}

func AppendFacts(
	ctx context.Context,
	tx models.Tx,
	space string,
	version int64,
	changes []FolderChange,
) error {
	for _, change := range changes {
		encoded, err := encodeFact(space, version, change)
		if err != nil {
			return err
		}
		if err := outbox.Append(ctx, tx, encoded); err != nil {
			return err
		}
	}
	return nil
}

func encodeFact(
	space string,
	version int64,
	change FolderChange,
) (
	encoded []byte,
	err error,
) {
	payload, err := json.Marshal(change.Record)
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	encoded, err = json.Marshal(fact{
		ID:      fmt.Sprintf("%s/%d/%s", space, version, change.Record.ID),
		Name:    change.Name,
		Target:  change.Record.ID,
		Space:   space,
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return encoded, nil
}
