package quiet

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type Deps struct {
	Ledger interface {
		State(ctx context.Context, threadID string) (ledger.State, error)
	}
	Records interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	Asked     func(threadID string) terminal.Wait
	Owed      func(ctx context.Context, threadID string) bool
	Sending   func(threadID string) bool
	Telemetry func(threadID string) (modeltelemetry.Telemetry, bool)
}
