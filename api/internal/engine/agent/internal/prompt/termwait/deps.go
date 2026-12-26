package termwait

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait/source"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Runners   source.Runners
	Ledger    ledger.Ledger
	Screens   source.Screens
	Providers port.ProviderScreens
	Publish   func(threadID string, wait terminal.Wait)
	OnNotice  func(ctx context.Context, runner model.Runner, notice provider.TerminalNotice)
	Interval  time.Duration
}
