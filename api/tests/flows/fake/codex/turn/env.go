package turn

import (
	"context"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
)

type Env struct {
	Wire        *wire.Wire
	Ids         port.Minter
	Pace        port.Pacer
	Sessions    port.Sessions
	Tools       port.Tools
	ExitDelayMS *atomic.Int64
	Play        func(ctx context.Context, t *Turn, steps []sequence.Step) error
}
