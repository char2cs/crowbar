package turn

import (
	"slices"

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
	current, running := st.RunningTurn()
	unnamed := running && current.ProviderTurnID == "" && current.RunnerID == src.RunnerID
	switch {
	case known && running, unnamed && awaitsWords(st, src):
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
	if taken := takenBy(st, src); len(taken) > 0 {
		return openCrowbarPrompts(st, started, src, taken)
	}
	if src.Prompt.Text == "" {
		return bareTurn(started)
	}
	overtaken, err := ledger.SettleOvertaken(st, src.RunnerID, src.Command)
	if err != nil {
		return nil, err
	}
	opened, err := providerPromptTurn(started, src)
	return append(overtaken, opened...), err
}

func openCrowbarPrompts(
	st modelledger.State,
	started session.TurnStarted,
	src ingest.Source,
	taken []prompt.Prompt,
) (
	[]modelledger.Row,
	error,
) {
	started.RequestID = taken[0].RequestID
	row, err := modelledger.NewRow(modelledger.KindTurnStarted, taken[0].TurnID, "", started)
	if err != nil {
		return nil, err
	}
	joined, err := settleJoined(st, taken[1:])
	if err != nil {
		return nil, err
	}
	ran, err := settleRunBefore(st, src, taken[0])
	if err != nil {
		return nil, err
	}
	left, err := withdrawCopies(st, taken)
	return slices.Concat([]modelledger.Row{row}, joined, ran, left), err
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
	current, running := st.RunningTurn()
	stays := running && !movedOn(st, current, providerTurnID, src)
	announced := known || stays
	if announced || compactingIn == providerTurnID {
		return nil, nil
	}
	left, err := prompt.EndTurn(st, prompt.TurnStatusDone, ledgerturn.ReasonSuperseded)
	if err != nil {
		return nil, err
	}
	opened, err := bareTurn(session.TurnStarted{
		ProviderTurnID: providerTurnID, RunnerID: src.RunnerID, Provider: src.Provider,
		SessionID: src.SessionID, Persists: src.Persists,
	})
	return append(left, opened...), err
}

func movedOn(
	st modelledger.State,
	current ledgerturn.Turn,
	providerTurnID string,
	src ingest.Source,
) bool {
	elsewhere := current.RunnerID == src.RunnerID && !current.Names(providerTurnID)
	opening, _ := st.Receipt(current.RequestID)
	typed := opening.Delivery == ledgerprompt.DeliveryType || len(st.JoinedPrompts()) > 0
	return elsewhere && typed
}
