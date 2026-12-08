package migration

type HandoffSources struct {
	Records    LegacyRecords
	Placements LegacyPlacements
	Ledger     HandoffLedger
	Store      HandoffStore
}
