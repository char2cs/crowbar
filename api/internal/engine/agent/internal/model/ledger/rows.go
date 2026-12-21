package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func DecodeBody[B any](
	r ledger.Row,
) (
	body B,
	err error,
) {
	return ledger.DecodeBody[B](r)
}

func NewRow[B any](
	kind ledger.Kind,
	turnID string,
	scope string,
	body B,
) (
	ledger.Row,
	error,
) {
	return ledger.NewRow[B](kind, turnID, scope, body)
}

func Preview(
	r ledger.Row,
	limit int,
) ledger.Row {
	return ledger.Preview(r, limit)
}
