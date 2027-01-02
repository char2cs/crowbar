package lead

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

type Deps struct {
	Record     func(ctx context.Context, threadID string) (record.Record, error)
	Logs       chatlog.Read
	MCPEnabled func(ctx context.Context, providerID string) (bool, error)
	Keep       func(threadID, name string, data []byte) (path string, err error)
}
