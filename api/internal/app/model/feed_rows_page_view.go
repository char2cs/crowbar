package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type FeedRowsPageView struct {
	Rows []ledger.Row `json:"rows"`
	From int64        `json:"from"`
}
