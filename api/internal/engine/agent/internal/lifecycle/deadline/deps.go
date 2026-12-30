package deadline

import (
	"context"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Deps struct {
	Records interface {
		Get(ctx context.Context, id string) (record.Record, error)
		Apply(ctx context.Context, c asynxModels.Command[record.Record]) (record.Record, error)
	}
	Now    func() time.Time
	After  func(wait time.Duration, ring func()) (stop func())
	Expire func(ctx context.Context, threadID string)
}
