package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
)

func (t Tx) AppendFact(
	ctx context.Context,
	fact []byte,
) error {
	if err := outbox.Append(ctx, t.rows, fact); err != nil {
		return fmt.Errorf("repository/operation: fact: %w", err)
	}
	return nil
}
