package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type Deps struct {
	Records interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	Ledger interface {
		State(ctx context.Context, threadID string) (ledger.State, error)
	}
	Turns interface {
		Turns(ctx context.Context, threadID string) ([]chat.LedgerTurn, error)
	}
	Providers interface {
		List(ctx context.Context) ([]agent.Provider, error)
	}
	Judge quiet.Judge
}
