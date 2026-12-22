package due

import (
	"context"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Deps struct {
	Ledger interface {
		Do(
			ctx context.Context,
			chatID string,
			decide func(modelledger.State) ([]modelledger.Row, error),
		) ([]modelledger.Row, modelledger.State, error)
		State(ctx context.Context, chatID string) (modelledger.State, error)
	}
	Records interface {
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
	}
}
