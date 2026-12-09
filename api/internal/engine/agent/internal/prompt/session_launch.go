package prompt

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SessionLaunch struct {
	ResumeID  string
	Assign    *ledger.Row
	AfterLoss bool
	RelayID   string
}

func launchSession(
	st ledger.State,
	d *descriptor.Descriptor,
) (
	SessionLaunch,
	error,
) {
	conversation, ok := st.Conversation(d.ID)
	if ok && conversation.Resumable() {
		return SessionLaunch{ResumeID: conversation.SessionID, RelayID: conversation.RelayID}, nil
	}
	launch := SessionLaunch{AfterLoss: ok && conversation.State == ledger.ConversationLost}
	if spawn.SessionPinsRelay(d) {
		launch.RelayID = uuid.NewString()
	}
	if _, assigns := spawn.SessionAssignArg(d); !assigns {
		return launch, nil
	}
	row, err := ledger.Assign(st, d.ID, uuid.NewString())
	if err != nil {
		return SessionLaunch{}, fmt.Errorf("prompt: assign session: %w", err)
	}
	launch.Assign = &row
	return launch, nil
}

func (p *Prompt) planLaunch(
	ctx context.Context,
	threadID string,
	d *descriptor.Descriptor,
) (
	SessionLaunch,
	error,
) {
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return SessionLaunch{}, fmt.Errorf("prompt: plan launch: %w", err)
	}
	return launchSession(st, d)
}

func (l SessionLaunch) Steps(
	d *descriptor.Descriptor,
) (
	[]spawn.Step,
	error,
) {
	if l.ResumeID != "" {
		return resumeInjectionSteps(d, l.ResumeID), nil
	}
	if l.Assign == nil {
		return nil, nil
	}
	bound, err := ledger.DecodeBody[ledger.SessionBound](*l.Assign)
	if err != nil {
		return nil, fmt.Errorf("prompt: assign session: %w", err)
	}
	arg, _ := spawn.SessionAssignArg(d)
	return sessionArgSteps(arg, bound.SessionID), nil
}
