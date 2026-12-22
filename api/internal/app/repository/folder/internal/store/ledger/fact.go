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
		head := fact{Name: change.Name, Target: change.Record.ID, Space: space}
		if err := appendFact(ctx, tx, version, head, change.Record); err != nil {
			return err
		}
	}
	return nil
}

func appendFact(
	ctx context.Context,
	tx models.Tx,
	version int64,
	head fact,
	body any,
) error {
	encoded, err := encodeFact(version, head, body)
	if err != nil {
		return err
	}
	return outbox.Append(ctx, tx, encoded)
}

func encodeFact(
	version int64,
	head fact,
	body any,
) (
	encoded []byte,
	err error,
) {
	head.Payload, err = json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	head.ID = fmt.Sprintf("%s/%d/%s", head.Space, version, head.Target)
	encoded, err = json.Marshal(head)
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return encoded, nil
}
