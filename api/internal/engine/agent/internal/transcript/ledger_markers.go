package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

const (
	LedgerMarkerFromRecord       = ledger.MarkerFromRecord
	LedgerMarkerProviderSwitched = ledger.MarkerProviderSwitched
	LedgerMarkerSessionChanged   = ledger.MarkerSessionChanged
	LedgerMarkerSessionConflict  = ledger.MarkerSessionConflict
	LedgerMarkerWarning          = ledger.MarkerWarning
	LedgerMarkerEffortChanged    = ledger.MarkerEffortChanged
	LedgerMarkerModelChanged     = ledger.MarkerModelChanged
)
