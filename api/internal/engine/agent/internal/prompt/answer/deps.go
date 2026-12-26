package answer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Desk     Waiting
	Record   func(ctx context.Context, id string) (record.Record, error)
	ByThread func(threadID string) (runner model.Runner, ok bool)
	Ledger   ledger.Ledger
	Agents   port.HookAgents
}
