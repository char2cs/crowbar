package feedview

import (
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Frame struct {
	Type  string
	Row   *row.Row
	Seq   int64
	From  int64
	Delta *ledger.Delta
	Live  *threadview.View
}
