package manifestfetch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
)

type Policies interface {
	Policy(ctx context.Context) manifest.Policy
}
