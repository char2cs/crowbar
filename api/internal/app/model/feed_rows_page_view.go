package model

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type FeedRowsPageView struct {
	Rows []ledgerrow.Row `json:"rows"`
	From int64           `json:"from"`
}
