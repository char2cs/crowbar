package lifecycle

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const passArgVerb = "pass_arg"

type SpawnLaunch struct {
	ResumeID  string
	Assign    *ledger.Row
	AfterLoss bool
	RelayID   string
}

func PlanLaunch(
	st ledger.State,
	d *descriptor.Descriptor,
) (
	launch SpawnLaunch,
	err error,
) {
	conversation, known := st.Conversation(d.ID)
	if known && conversation.Resumable() {
		return SpawnLaunch{ResumeID: conversation.SessionID, RelayID: conversation.RelayID}, nil
	}
	launch = SpawnLaunch{AfterLoss: known && conversation.State == ledger.ConversationLost}
	if spawn.SessionPinsRelay(d) {
		launch.RelayID = uuid.NewString()
	}
	if _, declared := spawn.SessionAssignArg(d); !declared {
		return launch, nil
	}
	row, err := ledger.Assign(st, d.ID, uuid.NewString())
	if err != nil {
		return SpawnLaunch{}, fmt.Errorf("lifecycle: assign session: %w", err)
	}
	launch.Assign = &row
	return launch, nil
}

func (l SpawnLaunch) Steps(
	d *descriptor.Descriptor,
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
	bound, err := ledger.DecodeBody[ledger.SessionBound](*l.Assign)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: assign session: %w", err)
	}
	arg, _ := spawn.SessionAssignArg(d)
	return sessionArgSteps(arg, bound.SessionID), nil
}

func (l SpawnLaunch) Bind(
	ctx context.Context,
	store port.Ledger,
	threadID string,
) error {
	return l.append(ctx, store, threadID, l.assigned())
}

func (l SpawnLaunch) BindHandingRecord(
	ctx context.Context,
	store port.Ledger,
	threadID string,
) error {
	rows := l.assigned()
	if l.AfterLoss {
		marker, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerFromRecord})
		if err != nil {
			return fmt.Errorf("lifecycle: spawn runner: from-record marker: %w", err)
		}
		rows = append(rows, marker)
	}
	return l.append(ctx, store, threadID, rows)
}

func (l SpawnLaunch) assigned() (
	rows []ledger.Row,
) {
	if l.Assign != nil {
		rows = append(rows, *l.Assign)
	}
	return rows
}

func (l SpawnLaunch) append(
	ctx context.Context,
	store port.Ledger,
	threadID string,
	rows []ledger.Row,
) error {
	if len(rows) == 0 {
		return nil
	}
	if _, _, err := store.Append(ctx, threadID, rows...); err != nil {
		return fmt.Errorf("lifecycle: spawn runner: bind launch: %w", err)
	}
	return nil
}

func resumeSteps(
	d *descriptor.Descriptor,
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
	parts := strings.Fields(spawn.Expand(arg, model.TemplateCtx{ID: sessionID}))
	steps = make([]spawn.Step, 0, len(parts))
	for _, part := range parts {
		steps = append(steps, spawn.Step{Verb: passArgVerb, Args: map[string]any{"positional": part}})
	}
	return steps
}
