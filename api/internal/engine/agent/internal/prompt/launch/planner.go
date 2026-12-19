package launch

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Planner struct {
	ledger   port.Ledger
	args     capability.SessionArgs
	restarts capability.RestartPlans
}

func NewPlanner(
	ledger port.Ledger,
	args capability.SessionArgs,
	restarts capability.RestartPlans,
) *Planner {
	return &Planner{ledger: ledger, args: args, restarts: restarts}
}

func (p *Planner) Plan(
	ctx context.Context,
	threadID string,
	d *mapping.AliasDescriptor,
) (
	SessionLaunch,
	error,
) {
	st, err := p.ledger.State(ctx, threadID)
	if err != nil {
		return SessionLaunch{}, fmt.Errorf("prompt: plan launch: %w", err)
	}
	return p.launchSession(st, d)
}

func (p *Planner) launchSession(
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
	if p.restarts.SessionPinsRelay(d) {
		launch.RelayID = uuid.NewString()
	}
	if _, assigns := p.args.SessionAssignArg(d); !assigns {
		return launch, nil
	}
	row, err := transcript.LedgerAssign(st, d.ID, uuid.NewString())
	if err != nil {
		return SessionLaunch{}, fmt.Errorf("prompt: assign session: %w", err)
	}
	launch.Assign = &row
	return launch, nil
}
