package apiwire

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

type Dial func(ctx context.Context) (jsonrpcwire.Transport, error)
