package prepare

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func PlanLaunch(
	st ledger.State,
	d *spawn.AliasDescriptor,
) (
	launch delivery.SessionLaunch,
	err error,
) {
	conversation, known := st.Conversation(d.ID)
	if known && conversation.Resumable() {
		return delivery.SessionLaunch{ResumeID: conversation.SessionID, RelayID: conversation.RelayID}, nil
	}
	launch = delivery.SessionLaunch{AfterLoss: known && conversation.State == session.ConversationLost}
	if spawn.SessionPinsRelay(d) {
		launch.RelayID = uuid.NewString()
	}
	if _, declared := spawn.SessionAssignArg(d); !declared {
		return launch, nil
	}
	row, err := session.Assign(st, d.ID, uuid.NewString())
	if err != nil {
		return delivery.SessionLaunch{}, fmt.Errorf("lifecycle: assign session: %w", err)
	}
	launch.Assign = &row
	return launch, nil
}

func resumeSteps(
	d *spawn.AliasDescriptor,
	sessionID string,
) []spawn.Step {
	arg, declared := spawn.ResumeArg(d)
	if sessionID == "" || !declared {
		return nil
	}
	return sessionArgSteps(arg, sessionID)
}

func sessionArgSteps(
	arg string,
	sessionID string,
) (
	steps []spawn.Step,
) {
	parts := strings.Fields(spawn.Expand(arg, template.Values{ID: sessionID}))
	steps = make([]spawn.Step, 0, len(parts))
	for _, part := range parts {
		steps = append(steps, spawn.Step{Verb: spawnstep.PassArgVerb, Args: map[string]any{"positional": part}})
	}
	return steps
}

func LaunchSteps(
	l delivery.SessionLaunch,
	d *spawn.AliasDescriptor,
) (
	steps []spawn.Step,
	err error,
) {
	if l.ResumeID != "" {
		return resumeSteps(d, l.ResumeID), nil
	}
	if l.Assign == nil {
		return nil, nil
	}
	bound, err := ledger.DecodeBody[session.Bound](*l.Assign)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: assign session: %w", err)
	}
	arg, _ := spawn.SessionAssignArg(d)
	return sessionArgSteps(arg, bound.SessionID), nil
}
