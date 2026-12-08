package transcript

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func openProviderTurn(
	st ledger.State,
	providerTurnID string,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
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

func openRows(
	st ledger.State,
	started ledger.TurnStarted,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
	switch src.Prompt.Origin {
	case "":
		return bareTurn(started)
	case ledger.OriginProvider:
		return openProviderPrompt(st, started, src)
	}
	return providerPromptTurn(started, src)
}

func openProviderPrompt(
	st ledger.State,
	started ledger.TurnStarted,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
	if taken := receivedFor(st, src); len(taken) > 0 {
		started.RequestID = taken[0].RequestID
		row, err := ledger.NewRow(ledger.KindTurnStarted, taken[0].TurnID, "", started)
		if err != nil {
			return nil, err
		}
		joined, err := settleJoined(st, taken[1:])
		return append([]ledger.Row{row}, joined...), err
	}
	if src.Prompt.Text == "" {
		return bareTurn(started)
	}
	overtaken, err := ledger.SettleOvertaken(st, src.RunnerID)
	if err != nil {
		return nil, err
	}
	opened, err := providerPromptTurn(started, src)
	return append(overtaken, opened...), err
}

func providerPromptTurn(
	started ledger.TurnStarted,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
	turnID := uuid.NewString()
	message, err := ledger.NewRow(ledger.KindUserMessage, turnID, "",
		ledger.UserMessage{Text: src.Prompt.Text, Origin: src.Prompt.Origin})
	if err != nil {
		return nil, err
	}
	row, err := ledger.NewRow(ledger.KindTurnStarted, turnID, "", started)
	return []ledger.Row{message, row}, err
}

func bareTurn(
	started ledger.TurnStarted,
) (
	[]ledger.Row,
	error,
) {
	row, err := ledger.NewRow(ledger.KindTurnStarted, uuid.NewString(), "", started)
	return []ledger.Row{row}, err
}

func unannouncedTurn(
	st ledger.State,
	providerTurnID string,
	src RowSource,
) (
	[]ledger.Row,
	error,
) {
	skips := !src.OpensTurn || !src.Held || providerTurnID == "" || !startsOn(st, src.RunnerID)
	if skips {
		return nil, nil
	}
	_, known := st.ProviderTurn(providerTurnID)
	_, compactingIn := st.Compaction()
	_, running := st.RunningTurn()
	announced := known || running
	if announced || compactingIn == providerTurnID {
		return nil, nil
	}
	return bareTurn(ledger.TurnStarted{
		ProviderTurnID: providerTurnID, RunnerID: src.RunnerID, Provider: src.Provider,
		SessionID: src.SessionID, Persists: src.Persists,
	})
}
