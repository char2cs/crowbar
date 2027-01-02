package extension

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type Deps struct {
	Reader interface {
		Get(ctx context.Context, id string) (record.Record, error)
		List(ctx context.Context, spaceID string) ([]record.Record, error)
		IsWorking(id domainthread.ID) bool
	}
	Writer interface {
		Create(ctx context.Context, spec creator.Spec) (record.Record, error)
		Start(ctx context.Context, id string) (record.Record, error)
		Delete(ctx context.Context, id string) ([]string, error)
	}
	Relocator interface {
		Move(ctx context.Context, id string, move runner.Move) (bool, error)
		ApplyMove(ctx context.Context, id, requestID, note string) error
	}
	Runs interface {
		Send(ctx context.Context, threadID, text, requestID, providerID string, chosen *selection.Chat) (submission.Submission, error)
	}
	Ledger interface {
		Summary(ctx context.Context, chatID string) (modelledger.Summary, error)
		Summaries(ctx context.Context, chatIDs []string) (map[string]modelledger.Summary, error)
	}
	Folders placement.Threads
	Owned   placement.Owned
}
