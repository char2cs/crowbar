package ledger

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
)

func DecodeBody[B any](
	r ledgerrow.Row,
) (
	body B,
	err error,
) {
	return ledgerrow.DecodeBody[B](r)
}

func NewRow[B any](
	kind ledgerrow.Kind,
	turnID string,
	scope string,
	body B,
) (
	ledgerrow.Row,
	error,
) {
	return ledgerrow.NewRow[B](kind, turnID, scope, body)
}

func RunBefore(page []ledgerrow.Row) *Run { return work.RunBefore(page) }

func Preview(
	r ledgerrow.Row,
	caps ledgerrow.PreviewCaps,
) ledgerrow.Row {
	return ledgerrow.Preview(r, caps)
}
