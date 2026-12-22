package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type FeedFrameView struct {
	Type  string
	Row   *row.Row
	Seq   int64
	From  int64
	Delta *ledger.Delta
	Live  *ThreadView
}
