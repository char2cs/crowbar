package transcript

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func mapAsk(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	scope string,
) (
	rows []ledger.Row,
	fx RowEffects,
	err error,
) {
	ask, err := askOf(ev)
	if err != nil {
		return nil, RowEffects{}, err
	}
	unbound := bindTool(st, scope, &ask, ev.Choice)
	if id, ok := st.SameAsk(scope, ask); ok {
		return nil, RowEffects{HoldAsk: heldAgain(st, id, src)}, nil
	}
	live := startsOn(st, src.RunnerID)
	held := src.Answerable && ask.Kind != "" && live
	ask.AskID = "choice-" + uuid.NewString()
	ask.Answerable = held
	if unbound {
		fx.Unbound = ask.AskID
	}
	turnID, _ := turnFor(st, src, scope, ev.TurnID)
	row, err := ledger.NewRow(ledger.KindAsk, turnID, scope, ask)
	if err != nil {
		return nil, RowEffects{}, err
	}
	if held {
		fx.HoldAsk = ask.AskID
		return []ledger.Row{row}, fx, nil
	}
	refusedByAPI := src.Channel == session.ChannelAPI
	waiting := live && !refusedByAPI && waitedOn(st, scope)
	if waiting {
		return []ledger.Row{row}, fx, nil
	}
	resolution := ledger.ResolutionAbandoned
	if refusedByAPI {
		resolution = ledger.ResolutionRefused
	}
	resolved := ledger.AskResolved{AskID: ask.AskID, Resolution: resolution}
	closed, err := ledger.NewRow(ledger.KindAskResolved, turnID, scope, resolved)
	return []ledger.Row{row, closed}, fx, err
}

func bindTool(
	st ledger.State,
	scope string,
	ask *ledger.Ask,
	choice *modelchoice.Prompt,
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
	src RowSource,
) string {
	for _, pending := range st.PendingAsks() {
		holdsAgain := pending.AskID == askID && pending.Answerable && src.Answerable
		if holdsAgain {
			return askID
		}
	}
	return ""
}
