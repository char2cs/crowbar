package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/google/uuid"
)

type SessionLaunch struct {
	ResumeID  string
	Assign    *transcript.AliasLedgerRow
	AfterLoss bool
	RelayID   string
}

func launchSession(
	args SessionArgs,
	restarts RestartPlans,
	st transcript.AliasLedgerState,
	d *mapping.AliasDescriptor,
) (
	launch SessionLaunch,
	err error,
) {
	conversation, ok := st.Conversation(d.ID)
	if ok && conversation.Resumable() {
		return SessionLaunch{ResumeID: conversation.SessionID, RelayID: conversation.RelayID}, nil
	}
	launch = SessionLaunch{AfterLoss: ok && conversation.State == transcript.LedgerConversationLost}
	if restarts.SessionPinsRelay(d) {
		launch.RelayID = uuid.NewString()
	}
	if _, assigns := args.SessionAssignArg(d); !assigns {
		return launch, nil
	}
	row, err := transcript.LedgerAssign(st, d.ID, uuid.NewString())
	if err != nil {
		return SessionLaunch{}, fmt.Errorf("prompt: assign session: %w", err)
	}
	launch.Assign = &row
	return launch, nil
}

func (p *Prompt) planLaunch(
	ctx context.Context,
	threadID string,
	d *mapping.AliasDescriptor,
) (
	SessionLaunch,
	error,
) {
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return SessionLaunch{}, fmt.Errorf("prompt: plan launch: %w", err)
	}
	return launchSession(p.deps.SessionArgs, p.deps.RestartPlans, st, d)
}

func (l SessionLaunch) Steps(
	args SessionArgs,
	d *mapping.AliasDescriptor,
) (
	[]spawn.Step,
	error,
) {
	if l.ResumeID != "" {
		return resumeInjectionSteps(args, d, l.ResumeID), nil
	}
	if l.Assign == nil {
		return nil, nil
	}
	bound, err := transcript.LedgerDecodeBody[transcript.AliasLedgerSessionBound](*l.Assign)
	if err != nil {
		return nil, fmt.Errorf("prompt: assign session: %w", err)
	}
	arg, _ := args.SessionAssignArg(d)
	return sessionArgSteps(arg, bound.SessionID), nil
}
