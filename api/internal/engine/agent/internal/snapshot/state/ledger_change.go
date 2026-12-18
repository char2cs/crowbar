package state

type LedgerChange struct {
	Facts LedgerFacts
	Moved bool
}
