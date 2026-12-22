package turn

import (
	"github.com/google/uuid"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func OpenProviderTurn(
	st modelledger.State,
	providerTurnID string,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	if !src.Held || !ingest.StartsOn(st, src.RunnerID) {
		return nil, nil
	}
	started := session.TurnStarted{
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
	rows, err := prompt.EndTurn(st, prompt.TurnStatusDone, ledgerturn.ReasonSuperseded)
	if err != nil {
		return nil, err
	}
	opened, err := openRows(st, started, src)
	return append(rows, opened...), err
}

func openRows(
	st modelledger.State,
	started session.TurnStarted,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	switch src.Prompt.Origin {
	case "":
		return bareTurn(started)
	case ledgerprompt.OriginProvider:
		return openProviderPrompt(st, started, src)
	}
	return providerPromptTurn(started, src)
}

func openProviderPrompt(
	st modelledger.State,
	started session.TurnStarted,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	if taken := receivedFor(st, src); len(taken) > 0 {
		started.RequestID = taken[0].RequestID
		row, err := modelledger.NewRow(modelledger.KindTurnStarted, taken[0].TurnID, "", started)
		if err != nil {
			return nil, err
		}
		joined, err := settleJoined(st, taken[1:])
		return append([]modelledger.Row{row}, joined...), err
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
	started session.TurnStarted,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	turnID := uuid.NewString()
	message, err := modelledger.NewRow(modelledger.KindUserMessage, turnID, "",
		prompt.UserMessage{Text: src.Prompt.Text, Origin: src.Prompt.Origin})
	if err != nil {
		return nil, err
	}
	row, err := modelledger.NewRow(modelledger.KindTurnStarted, turnID, "", started)
	return []modelledger.Row{message, row}, err
}

func bareTurn(
	started session.TurnStarted,
) (
	[]modelledger.Row,
	error,
) {
	row, err := modelledger.NewRow(modelledger.KindTurnStarted, uuid.NewString(), "", started)
	return []modelledger.Row{row}, err
}

func UnannouncedTurn(
	st modelledger.State,
	providerTurnID string,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	skips := !src.OpensTurn || !src.Held || providerTurnID == "" || !ingest.StartsOn(st, src.RunnerID)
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
	return bareTurn(session.TurnStarted{
		ProviderTurnID: providerTurnID, RunnerID: src.RunnerID, Provider: src.Provider,
		SessionID: src.SessionID, Persists: src.Persists,
	})
}
