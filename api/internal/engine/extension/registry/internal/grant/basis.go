package grant

type Basis string

const (
	BasisInstall Basis = "install"
	BasisTurnOn  Basis = "turn-on"
	BasisApprove Basis = "approve"
	BasisReview  Basis = "review"
)
