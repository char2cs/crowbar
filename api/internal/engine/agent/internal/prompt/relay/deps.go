package relay

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Ledger          ledgerport.Ledger
	Connected       func(runnerID string) bool
	Push            func(ctx context.Context, runnerID string, values map[string]string) error
	LoseAPISession  func(ctx context.Context, threadID string, live model.Runner, sessionID string, cause error)
	RecordInjection func(runnerID string, docs ...string)
	Selection       func(ctx context.Context, threadID string, live model.Runner, d *mapping.AliasDescriptor) (bool, error)
	Dispatch        func(threadID, text string) (string, error)
	Record          func(ctx context.Context, entry ledger.Entry) (note string, err error)
	Fail            func(ctx context.Context, threadID, requestID string, cause error) error
	Commit          func(ctx context.Context, threadID, requestID, runnerID string) (submission.Submission, error)
}
