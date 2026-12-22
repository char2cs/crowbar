package halt

type Reason string

const (
	LayoutNewer      Reason = "layout_newer"
	LayoutUnreadable Reason = "layout_unreadable"
	LedgerCorrupt    Reason = "ledger_corrupt"
	IOFailed         Reason = "io_failed"
	PlanFailed       Reason = "plan_failed"
	Preflight        Reason = "preflight_failed"
	StepFailed       Reason = "step_failed"
	VerifyFailed     Reason = "verify_failed"
	NoImpl           Reason = "no_implementation"
)
