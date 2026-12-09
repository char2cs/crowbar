package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func PreviewLedgerRow(
	r AliasLedgerRow,
	limit int,
) AliasLedgerRow {
	return ledger.Preview(r, limit)
}
