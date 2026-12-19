package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type FeedFrameView struct {
	Type  string
	Row   *ledger.Row
	Seq   int64
	From  int64
	Delta *ledger.FeedDelta
	Live  *ThreadView
}
