package cycle

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func reconnectCycle(
	ctx context.Context,
	flow harness.Flow,
) error {
	return wrapCycle("reconnect", flow.Reconnect(ctx))
}
