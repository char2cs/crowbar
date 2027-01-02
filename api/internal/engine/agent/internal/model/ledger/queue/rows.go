package queue

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Add(
	message queue.Message,
) (
	[]row.Row,
	error,
) {
	return one(row.KindPromptQueued, message)
}

func Withdraw(
	requestID string,
	takeBack string,
) (
	[]row.Row,
	error,
) {
	return one(row.KindPromptSettled, prompt.Settled{RequestID: requestID, Reason: prompt.ReasonRetracted, TakeBack: takeBack})
}

func Stop(
	hold queue.Hold,
) (
	[]row.Row,
	error,
) {
	hold.Phase = queue.Held
	return one(row.KindQueue, hold)
}

func Release() (
	[]row.Row,
	error,
) {
	return one(row.KindQueue, queue.Hold{Phase: queue.Released})
}

func one(
	kind row.Kind,
	body any,
) (
	[]row.Row,
	error,
) {
	r, err := row.NewRow(kind, "", "", body)
	return []row.Row{r}, err
}
