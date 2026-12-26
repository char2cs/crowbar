package canonical

type ShellEvent struct {
	ID, Status, Summary, Note string
	ExitCode                  *int
}
