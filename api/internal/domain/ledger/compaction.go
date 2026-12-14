package ledger

type compaction struct {
	open           bool
	providerTurnID string
	turnID         string
	runnerID       string
	detail         string
}
