package prompt

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type TermwaitDeps struct {
	Runners   TermwaitRunners
	Ledger    port.Ledger
	Screens   TermwaitScreens
	Providers port.ProviderScreens
	Publish   func(threadID string, wait domain.AgentTerminalWait)
	OnNotice  func(ctx context.Context, runner model.Runner, notice model.TerminalNotice)
	Interval  time.Duration
}
