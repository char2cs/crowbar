package lifecycle

type Desired string

const (
	DesiredEnabled      Desired = "enabled"
	DesiredDisabled     Desired = "disabled"
	DesiredUninstalling Desired = "uninstalling"
)
