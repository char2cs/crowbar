package guard

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Ledger   port.Ledger
	ByThread func(threadID string) (model.Runner, bool)
	ByRunner func(runnerID string) (model.Runner, bool)
	Orphaned func(ctx context.Context, threadID string) (ledger.State, error)
	Prior    func(st ledger.State, requestID, text string) (prompt.Prompt, bool, error)
}
