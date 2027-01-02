package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Deps struct {
	Holds    lease.Holds
	Parks    exclusion.Parks
	Ledger   ledger.Ledger
	Sweep    ledger.Sweep
	Terminal terminalport.Host
	Records  interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	RequireFolder func(dir string) error
	Runners       interface {
		ByThread(threadID string) (runner model.Runner, ok bool)
		ByRunner(runnerID string) (runner model.Runner, ok bool)
		Unending(runnerID string) (runner model.Runner, ok bool)
	}
	Settling interface {
		View(threadID string) (view table.View, ok bool)
		AwaitDormant(ctx context.Context, threadID string) (runner model.Runner, live bool, err error)
	}
	Order interface {
		InTurnOrder(threadID string, run func())
	}
	Launches interface {
		BeginLaunch(runnerID string) (end func())
		Launching(runnerID string) bool
	}
	Agents interface {
		Resolve(ctx context.Context, threadID, providerID string) (submission.Target[*mapping.AliasDescriptor], error)
	}
	Homes interface {
		Home() (string, error)
	}
	PromptPlans interface {
		FreshPromptSteps(d *mapping.AliasDescriptor) ([]spawn.Step, bool)
		ResumePromptSteps(d *mapping.AliasDescriptor) ([]spawn.Step, bool)
	}
	SessionArgs interface {
		ResumeArg(d *mapping.AliasDescriptor) (string, bool)
		SessionAssignArg(d *mapping.AliasDescriptor) (string, bool)
	}
	RestartPlans interface {
		SessionPinsRelay(d *mapping.AliasDescriptor) bool
		RestartRequired(d *mapping.AliasDescriptor, launched, desired selection.Selection) bool
	}
	Paths interface {
		AttachmentsDir(crowbarHome, threadID string) string
	}
	Spawner interface {
		Spawn(ctx context.Context, threadID, providerID string, in modeldelivery.SpawnInput) (runnerID string, err error)
	}
	Displacer interface {
		MarkDisplaced(threadID string)
		QuitOutgoing(ctx context.Context, threadID string) error
	}
	API interface {
		Push(ctx context.Context, runnerID string, values map[string]string) error
		Connected(runnerID string) bool
	}
	Losses interface {
		LoseAPISession(ctx context.Context, threadID string, live model.Runner, sessionID string, cause error)
	}
	Screens interface {
		Await(ctx context.Context, sessionID string, ready func(terminal.ScreenState) bool) error
		AtWork(d *mapping.AliasDescriptor, sessionID string) bool
	}
	AtTerminal func(threadID string) bool
	Dialogs    interface {
		DialogShowing(d *mapping.AliasDescriptor, screen string) bool
	}
	Commands interface {
		Settle(ctx context.Context, threadID string)
	}
	Attached interface {
		Attached(runnerID string) bool
	}
	Sigils interface {
		Guard(chars []string, escape, threadID, text string) string
	}
	Offers interface {
		Models(d *mapping.AliasDescriptor) []string
		Efforts(d *mapping.AliasDescriptor, model string) []string
	}
	Handoffs   delivery.Handoffs
	Selections interface {
		SetSelection(ctx context.Context, id, model, effort string) error
	}
	Providers interface {
		RequireEnabled(ctx context.Context, id string) error
		MCPEnabled(ctx context.Context, id string) (bool, error)
	}
	Logs  chatlog.Read
	Files interface {
		Keep(threadID, name string, data []byte) (path string, err error)
	}
	Phases interface {
		Enter(ctx context.Context, threadID string, current model.Phase) (leave func())
	}
	Replacements interface {
		ReplacementPhase(threadID string) model.Phase
	}
	Interrupts interface {
		Interrupt(ctx context.Context, runner model.Runner) bool
	}
	Endings interface {
		MarkEnding(runner model.Runner, cause string) (retiring bool)
		EndMarked(ctx context.Context, runner model.Runner) error
	}
	Injections interface {
		RecordInjection(runnerID string, docs ...string)
	}
}
