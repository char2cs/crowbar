package turn

import (
	"slices"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	modelqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
)

func lateCopy(
	st modelledger.State,
	src ingest.Source,
) (
	again ledgerqueue.Message,
	found bool,
) {
	heard := unspaced(src.Prompt.Text)
	if heard == "" {
		return ledgerqueue.Message{}, false
	}
	for _, waiting := range st.Queue().Waiting() {
		sent, known := st.Receipt(waiting.RetryOf)
		gaveUp := known && sent.Failed()
		saysIt := sent.RunnerID == src.RunnerID && unspaced(sent.Text) == heard
		if gaveUp && saysIt {
			return waiting, true
		}
	}
	return ledgerqueue.Message{}, false
}

func withdrawCopies(
	st modelledger.State,
	taken []modelprompt.Prompt,
) (
	rows []modelledger.Row,
	err error,
) {
	for _, waiting := range st.Queue().Waiting() {
		isCopy := slices.ContainsFunc(taken, func(sent modelprompt.Prompt) bool {
			return sent.RequestID == waiting.RetryOf
		})
		if !isCopy {
			continue
		}
		left, err := modelqueue.Withdraw(waiting.RequestID, "")
		if err != nil {
			return nil, err
		}
		rows = append(rows, left...)
	}
	return rows, nil
}

func joinLate(
	st modelledger.State,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	again, late := lateCopy(st, src)
	if !late {
		return nil, nil
	}
	row, err := modelledger.NewRow(ledgerrow.KindPromptSettled, "", "", ledgerprompt.Settled{
		RequestID: again.RetryOf, Consumed: true, Reason: ledgerprompt.ReasonJoinedTurn,
	})
	if err != nil {
		return nil, err
	}
	left, err := modelqueue.Withdraw(again.RequestID, "")
	return append([]modelledger.Row{row}, left...), err
}
