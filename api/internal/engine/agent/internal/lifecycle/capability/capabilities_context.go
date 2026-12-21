package capability

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"
)

type CapabilitiesContext interface {
	Of(
		ctx context.Context,
		threadID string,
	) (
		view capcall.CapabilitiesView,
		err error,
	)
}
