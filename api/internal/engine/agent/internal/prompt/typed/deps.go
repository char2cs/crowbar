package typed

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Deps struct {
	Terminal        terminalport.Host
	Parks           exclusion.Parks
	Unending        func(runnerID string) (runner model.Runner, ok bool)
	InTurnOrder     func(threadID string, run func())
	Connected       func(runnerID string) bool
	Attached        func(runnerID string) bool
	Screen          func(sessionID string) (terminal.ScreenState, error)
	Await           func(ctx context.Context, sessionID string, ready func(terminal.ScreenState) bool) error
	Dialog          func(d *mapping.AliasDescriptor, screen string) bool
	Patience        time.Duration
	Ledger          ledgerport.Ledger
	GuardSigils     func(chars []string, escape, threadID, text string) string
	RecordInjection func(runnerID string, docs ...string)
	Selection       func(ctx context.Context, threadID string, live model.Runner, d *mapping.AliasDescriptor) (bool, error)
	Dispatch        func(threadID, text string) (string, error)
	Record          func(ctx context.Context, entry ledger.Entry) (note string, err error)
	Fail            func(ctx context.Context, threadID, requestID string, cause error) error
	Commit          func(ctx context.Context, threadID, requestID, runnerID string) (submission.Submission, error)

	TakesWhileWorking func(st ledger.State, live model.Runner, d *mapping.AliasDescriptor) bool
}
