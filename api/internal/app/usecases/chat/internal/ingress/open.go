package ingress

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func openProviderTurn(st ledger.State, providerTurnID string, src Source) ([]ledger.Row, error) {
	if !src.Held || !startsOn(st, src.RunnerID) {
		return nil, nil
	}
	started := ledger.TurnStarted{
		ProviderTurnID: providerTurnID, RunnerID: src.RunnerID, Provider: src.Provider,
		SessionID: src.SessionID, Persists: src.Persists,
	}
	_, known := st.ProviderTurn(providerTurnID)
	_, running := st.RunningTurn()
	switch {
	case known && running:
		return handOver(st, src)
	case known && !awaitsWords(st, src):
		return nil, nil
	case known:
		started.ProviderTurnID = ""
	}
	rows, err := ledger.EndTurn(st, ledger.TurnStatusDone, ledger.ReasonSuperseded)
	if err != nil {
		return nil, err
	}
	opened, err := openRows(st, started, src)
	return append(rows, opened...), err
}

func openRows(st ledger.State, started ledger.TurnStarted, src Source) ([]ledger.Row, error) {
	wordless := src.Prompt.Text == ""
	switch src.Prompt.Origin {
	case "":
		return bareTurn(started)
	case ledger.OriginProvider:
		if p, ok := pendingFor(st, src); ok {
			started.RequestID = p.RequestID
			row, err := ledger.NewRow(ledger.KindTurnStarted, p.TurnID, "", started)
			return []ledger.Row{row}, err
		}
		if wordless {
			return bareTurn(started)
		}
		overtaken, err := ledger.SettleOvertaken(st, src.RunnerID)
		if err != nil {
			return nil, err
		}
		opened, err := providerPromptTurn(started, src)
		return append(overtaken, opened...), err
	}
	return providerPromptTurn(started, src)
}

func pendingFor(st ledger.State, src Source) (ledger.Prompt, bool) {
	for _, p := range st.PendingPrompts() {
		if (src.Prompt.Text != "" && p.Text != src.Prompt.Text) || (p.RunnerID != "" && p.RunnerID != src.RunnerID) {
			continue
		}
		return p, true
	}
	return ledger.Prompt{}, false
}

func handOver(st ledger.State, src Source) ([]ledger.Row, error) {
	if !awaitsWords(st, src) {
		return nil, nil
	}
	p, _ := pendingFor(st, src)
	return ledger.Settle(st, func(q ledger.Prompt) bool { return q.RequestID == p.RequestID }, true, ledger.ReasonJoinedTurn)
}

func awaitsWords(st ledger.State, src Source) bool {
	if src.Prompt.Origin != ledger.OriginProvider || src.Prompt.Text == "" {
		return false
	}
	_, ok := pendingFor(st, src)
	return ok
}

func providerPromptTurn(started ledger.TurnStarted, src Source) ([]ledger.Row, error) {
	turnID := uuid.NewString()
	msg, err := ledger.NewRow(ledger.KindUserMessage, turnID, "",
		ledger.UserMessage{Text: src.Prompt.Text, Origin: src.Prompt.Origin})
	if err != nil {
		return nil, err
	}
	row, err := ledger.NewRow(ledger.KindTurnStarted, turnID, "", started)
	return []ledger.Row{msg, row}, err
}

func bareTurn(started ledger.TurnStarted) ([]ledger.Row, error) {
	row, err := ledger.NewRow(ledger.KindTurnStarted, uuid.NewString(), "", started)
	return []ledger.Row{row}, err
}

func unannouncedTurn(st ledger.State, providerTurnID string, src Source) ([]ledger.Row, error) {
	if !src.OpensTurn || !src.Held || providerTurnID == "" || !startsOn(st, src.RunnerID) {
		return nil, nil
	}
	_, known := st.ProviderTurn(providerTurnID)
	_, compactingIn := st.Compaction()
	_, running := st.RunningTurn()
	if known || running || compactingIn == providerTurnID {
		return nil, nil
	}
	return bareTurn(ledger.TurnStarted{
		ProviderTurnID: providerTurnID, RunnerID: src.RunnerID, Provider: src.Provider,
		SessionID: src.SessionID, Persists: src.Persists,
	})
}
