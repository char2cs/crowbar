package turn

import (
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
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

func withdrawCopy(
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
	return modelqueue.Withdraw(again.RequestID)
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
	left, err := withdrawCopy(st, src)
	return append([]modelledger.Row{row}, left...), err
}
