package extension

type InstallResult string

const (
	Installed        InstallResult = "installed"
	AlreadyInstalled InstallResult = "already-installed"
	Updated          InstallResult = "updated"
	AwaitingReview   InstallResult = "awaiting-review"
)
