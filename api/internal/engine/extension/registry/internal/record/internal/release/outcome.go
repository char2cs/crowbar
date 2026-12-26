package release

type Outcome string

const (
	OutcomeInstall          Outcome = "install"
	OutcomeAlreadyInstalled Outcome = "already-installed"
	OutcomeUpdate           Outcome = "update"
)
