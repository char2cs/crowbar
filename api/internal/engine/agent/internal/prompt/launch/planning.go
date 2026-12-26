package launch

import (
	"context"
	"fmt"

	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type planning struct {
	ledger    ledgerport.Ledger
	assignArg func(d *mapping.AliasDescriptor) (string, bool)
	pinsRelay func(d *mapping.AliasDescriptor) bool
}

func NewPlanner(
	ledger ledgerport.Ledger,
	assignArg func(d *mapping.AliasDescriptor) (string, bool),
	pinsRelay func(d *mapping.AliasDescriptor) bool,
) Planner {
	return &planning{ledger: ledger, assignArg: assignArg, pinsRelay: pinsRelay}
}

func (p *planning) Plan(
	ctx context.Context,
	threadID string,
	d *mapping.AliasDescriptor,
) (
	modeldelivery.SessionLaunch,
	error,
) {
	st, err := p.ledger.State(ctx, threadID)
	if err != nil {
		return modeldelivery.SessionLaunch{}, fmt.Errorf("prompt: plan launch: %w", err)
	}
	return p.launchSession(st, d)
}

func (p *planning) launchSession(
	st modelledger.State,
	d *mapping.AliasDescriptor,
) (
	launch modeldelivery.SessionLaunch,
	err error,
) {
	conversation, ok := st.Conversation(d.ID)
	if ok && conversation.Resumable() {
		return modeldelivery.SessionLaunch{ResumeID: conversation.SessionID, RelayID: conversation.RelayID}, nil
	}
	launch = modeldelivery.SessionLaunch{AfterLoss: ok && conversation.State == session.ConversationLost}
	if p.pinsRelay(d) {
		launch.RelayID = uuid.NewString()
	}
	if _, assigns := p.assignArg(d); !assigns {
		return launch, nil
	}
	row, err := session.Assign(st, d.ID, uuid.NewString())
	if err != nil {
		return modeldelivery.SessionLaunch{}, fmt.Errorf("prompt: assign session: %w", err)
	}
	launch.Assign = &row
	return launch, nil
}
