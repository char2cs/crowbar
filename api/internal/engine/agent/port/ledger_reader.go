package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type LedgerReader interface {
	Read(
		ctx context.Context,
		chatID string,
		afterSeq int64,
		limit int,
	) (
		[]ledger.Row,
		error,
	)
	View(
		ctx context.Context,
		chatID string,
		fn func(ledger.State) error,
	) error
	Watch(
		ctx context.Context,
		chatID string,
	) (
		ledger.State,
		<-chan struct{},
		error,
	)
}
