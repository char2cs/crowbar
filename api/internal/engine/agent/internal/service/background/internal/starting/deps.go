package starting

import (
	"context"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type Deps struct {
	Keys    claim.Keys
	Records interface {
		Get(ctx context.Context, id string) (record.Record, error)
		List(ctx context.Context) ([]record.Record, error)
		Apply(ctx context.Context, c asynxModels.Command[record.Record]) (record.Record, error)
	}
	Writer interface {
		Create(ctx context.Context, spec creator.Spec) (record.Record, error)
		Start(ctx context.Context, id string) (record.Record, error)
	}
	Runs interface {
		Send(ctx context.Context, threadID, text, requestID, providerID string, chosen *selection.Chat) (submission.Submission, error)
	}
	Providers interface {
		List(ctx context.Context) ([]agent.Provider, error)
		Default(ctx context.Context, preferred string) (string, error)
	}
	Failer interface {
		Fail(ctx context.Context, id, reason string) (record.Record, error)
	}
	Ledger  ledgerport.Ledger
	Folders placement.Owned
	Paths   interface {
		Path(ctx context.Context, folderID string) (string, error)
	}
	Roots   placement.Folders
	Judge   quiet.Judge
	Sending presence.Running
	Arm     func(ctx context.Context, threadID string, limit time.Duration) error
	Halt    func(ctx context.Context, threadID, cause string) error
	Changed func(threadID string)
}
