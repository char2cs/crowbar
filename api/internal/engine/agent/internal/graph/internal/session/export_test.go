package session

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

func NewOffLockEnder(
	ender process.Ending,
	background presence.Background,
) interface {
	EndOffLock(ctx context.Context, runner model.Runner, cause string)
} {
	return offLockEnder{ender: ender, background: background}
}

func NewResumeSettler(
	history ledgerport.Ledger,
) interface {
	Settle(ctx context.Context, threadID string, decide func(modelledger.State) ([]modelledger.Row, error))
} {
	return resumeSettler{ledger: history}
}
