package message

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	if r.Kind == row.KindAssistantText {
		return row.CheckTurnNamed(r, func(b AssistantText) bool { return b.MessageID != "" && b.Index >= IndexComplete })
	}
	return row.CheckTurnNamed(r, func(b Reasoning) bool { return b.Text != "" })
}
