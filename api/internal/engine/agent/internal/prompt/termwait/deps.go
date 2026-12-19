package termwait

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait/source"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Runners   source.Runners
	Ledger    port.Ledger
	Screens   source.Screens
	Providers port.ProviderScreens
	Publish   func(threadID string, wait transcript.AliasAgentTerminalWait)
	OnNotice  func(ctx context.Context, runner session.Runner, notice terminal.Notice)
	Interval  time.Duration
}
