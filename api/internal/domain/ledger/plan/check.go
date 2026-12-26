package plan

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	return row.CheckNamed(r, func(b Plan) bool { return b.Op == Replace || b.Op == Upsert })
}
