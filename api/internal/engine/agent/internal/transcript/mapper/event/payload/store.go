package payload

import (
	"context"

	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
)

type Store interface {
	Put(
		ctx context.Context,
		tool *modeltool.Event,
	) ingest.Refs
}
