package fact

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func MapAsk(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	scope string,
) (
	rows []ledger.Row,
	fx row.Effects,
	err error,
) {
	ask, err := payload.AskOf(ev)
	if err != nil {
		return nil, row.Effects{}, err
	}
	unbound := bindTool(st, scope, &ask, ev.Choice)
	if id, ok := st.SameAsk(scope, ask); ok {
		return nil, row.Effects{HoldAsk: heldAgain(st, id, src)}, nil
	}
	live := turn.StartsOn(st, src.RunnerID)
	held := src.Answerable && ask.Kind != "" && live
	ask.AskID = "choice-" + uuid.NewString()
	ask.Answerable = held
	if unbound {
		fx.Unbound = ask.AskID
	}
	turnID, _ := turn.For(st, src, scope, ev.TurnID)
	rowValue, err := ledger.NewRow(ledger.KindAsk, turnID, scope, ask)
	if err != nil {
		return nil, row.Effects{}, err
	}
	if held {
		fx.HoldAsk = ask.AskID
		return []ledger.Row{rowValue}, fx, nil
	}
	refusedByAPI := src.Channel == model.ChannelAPI
	waiting := live && !refusedByAPI && waitedOn(st, scope)
	if waiting {
		return []ledger.Row{rowValue}, fx, nil
	}
	resolution := ledger.ResolutionAbandoned
	if refusedByAPI {
		resolution = ledger.ResolutionRefused
	}
	resolved := ledger.AskResolved{AskID: ask.AskID, Resolution: resolution}
	closed, err := ledger.NewRow(ledger.KindAskResolved, turnID, scope, resolved)
	return []ledger.Row{rowValue, closed}, fx, err
}

func bindTool(
	st ledger.State,
	scope string,
	ask *ledger.Ask,
	choice *model.ChoicePrompt,
) bool {
	if choice == nil {
		return false
	}
	ask.InputKey = ledger.InputKey(choice.ToolInput)
	if choice.ToolName == "" {
		return false
	}
	var bound, open bool
	ask.ToolID, bound, open = st.OpenTool(scope, choice.ToolName, ask.InputKey)
	return !bound && open
}

func waitedOn(
	st ledger.State,
	scope string,
) bool {
	if _, known := st.SubagentOf(scope); scope == "" || !known {
		_, running := st.RunningTurn()
		return running
	}
	return st.ScopeWaits(scope)
}

func heldAgain(
	st ledger.State,
	askID string,
	src row.Source,
) string {
	for _, pending := range st.PendingAsks() {
		holdsAgain := pending.AskID == askID && pending.Answerable && src.Answerable
		if holdsAgain {
			return askID
		}
	}
	return ""
}
