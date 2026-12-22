package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindUserMessage {
		return row.CheckTurnNamed(r, func(UserMessage) bool { return true })
	}
	return row.CheckBody[Settled](r)
}
