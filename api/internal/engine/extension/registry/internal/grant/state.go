package grant

type State string

const (
	Approved      State = "approved"
	NeedsApproval State = "needs-approval"
	Revoked       State = "revoked"
)
