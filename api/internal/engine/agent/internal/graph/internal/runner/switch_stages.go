package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/displace"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type SwitchStages struct {
	Provider provider.Provider
	Resume   resume.Chat
}

func NewSwitchStages(
	history ledgerport.Ledger,
	reader ledgerport.Reader,
	live table.Table[runnerexit.Exit],
	holds lease.Holds,
	phases progress.Phases,
	settleStale func(
		ctx context.Context,
		threadID string,
	) error,
	providers supplier.Providers,
	descriptors supplier.Descriptors,
	conversations handoff.Conversations,
	owes func(
		ctx context.Context,
		threadID string,
		st ledger.State,
	) bool,
	ender displace.Ender,
	start func(
		ctx context.Context,
		threadID string,
		providerID string,
		in step.Input,
	) (
		string,
		error,
	),
	moveSurface func(
		ctx context.Context,
		threadID string,
		surface string,
	) error,
	resumed resume.Provider,
	records resume.Records,
) SwitchStages {
	orphans := orphan.NewOrphan(history, live)
	pending := orphan.NewPending(orphans, reader)
	gate := swap.NewGate(swap.NewSettled(live), settleStale, history, pending.WaitOut)
	launch := swaplaunch.NewLaunch(swaplaunch.Deps{
		Providers:   providers,
		Descriptors: descriptors,
		Store:       history,
		Clear:       gate.Clear,
		HandoffOf:   handoff.NewHandoff(conversations).Of,
		Displace:    displace.NewDisplace(live, orphans.Settle, owes, ender).Displace,
		Start:       start,
		PlanLaunch:  prepare.PlanLaunch,
	})
	return SwitchStages{
		Provider: provider.NewProvider(holds, phases, live, moveSurface, launch.SwitchLocked, records.Get),
		Resume:   resume.NewChat(holds, phases, live, resumed, launch.SwitchLocked, records),
	}
}
