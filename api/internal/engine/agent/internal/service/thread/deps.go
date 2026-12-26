package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type Deps struct {
	Thread interface {
		Get(ctx context.Context, id string) (record.Record, error)
		State(ctx context.Context, id string) (string, error)
	}
	Records interface {
		Get(ctx context.Context, id string) (record.Record, error)
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
		IDsBySpace(ctx context.Context, spaceID string) ([]string, error)
		Deleted(ctx context.Context, id string) (bool, error)
	}
	Running interface {
		Is(threadID string) bool
	}
	Offset threadport.Offset
}
