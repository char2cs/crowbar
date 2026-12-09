package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerDecodeBody[B any](
	row ledger.Row,
) (
	B,
	error,
) {
	return ledger.DecodeBody[B](row)
}
