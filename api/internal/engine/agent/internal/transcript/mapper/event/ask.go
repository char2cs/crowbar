package event

import (
	"github.com/google/uuid"

	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
)

func MapAsk(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	rows []modelledger.Row,
	fx ingest.Effects,
	err error,
) {
	ask, err := payload.AskOf(ev)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	unbound := bindTool(st, scope, &ask, ev.Choice)
	if id, ok := st.SameAsk(scope, ask); ok {
		return nil, ingest.Effects{HoldAsk: heldAgain(st, id, src)}, nil
	}
	live := ingest.StartsOn(st, src.RunnerID)
	held := src.Answerable && ask.Kind != "" && live
	ask.AskID = "choice-" + uuid.NewString()
	ask.Answerable = held
	if unbound {
		fx.Unbound = ask.AskID
	}
	turnID, _ := ingest.TurnFor(st, src, scope, ev.TurnID)
	rowValue, err := modelledger.NewRow(modelledger.KindAsk, turnID, scope, ask)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	if held {
		fx.HoldAsk = ask.AskID
		return []modelledger.Row{rowValue}, fx, nil
	}
	refusedByAPI := src.Channel == model.ChannelAPI
	waiting := live && !refusedByAPI && waitedOn(st, scope)
	if waiting {
		return []modelledger.Row{rowValue}, fx, nil
	}
	resolution := ledgerask.ResolutionAbandoned
	if refusedByAPI {
		resolution = ledgerask.ResolutionRefused
	}
	resolved := session.AskResolved{AskID: ask.AskID, Resolution: resolution}
	closed, err := modelledger.NewRow(modelledger.KindAskResolved, turnID, scope, resolved)
	return []modelledger.Row{rowValue, closed}, fx, err
}

func bindTool(
	st modelledger.State,
	scope string,
	ask *session.Ask,
	choice *modelchoice.Prompt,
) bool {
	if choice == nil {
		return false
	}
	ask.InputKey = ledgertool.InputKey(choice.ToolInput)
	if choice.ToolName == "" {
		return false
	}
	var bound, open bool
	ask.ToolID, bound, open = st.OpenTool(scope, choice.ToolName, ask.InputKey)
	return !bound && open
}

func waitedOn(
	st modelledger.State,
	scope string,
) bool {
	if _, known := st.SubagentOf(scope); scope == "" || !known {
		_, running := st.RunningTurn()
		return running
	}
	return st.ScopeWaits(scope)
}

func heldAgain(
	st modelledger.State,
	askID string,
	src ingest.Source,
) string {
	for _, pending := range st.PendingAsks() {
		holdsAgain := pending.AskID == askID && pending.Answerable && src.Answerable
		if holdsAgain {
			return askID
		}
	}
	return ""
}
