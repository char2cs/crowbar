package tool

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	return row.CheckNamed(r, func(b Call) bool {
		return b.ToolID != "" && (b.Phase == Pre || b.Phase == Post || b.Phase == Fail)
	})
}
