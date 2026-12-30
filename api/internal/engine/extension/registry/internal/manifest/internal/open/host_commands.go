package open

const (
	openFile    = "tabs.openFile"
	newTerminal = "tabs.newTerminal"
)

func HostCommands() []string {
	return []string{openFile, newTerminal}
}
