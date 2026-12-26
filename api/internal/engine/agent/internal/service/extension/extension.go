package extension

func New(
	deps Deps,
) Threads {
	return threading{
		reader:    deps.Reader,
		writer:    deps.Writer,
		relocator: deps.Relocator,
		runs:      deps.Runs,
		ledger:    deps.Ledger,
		folders:   deps.Folders,
		owned:     deps.Owned,
	}
}
