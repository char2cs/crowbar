package edit

func New(
	deps Deps,
) Writer {
	return writing{
		thread:    deps.Thread,
		stop:      deps.Stop,
		selection: deps.Selection,
		native:    deps.Native,
		table:     deps.Table,
		attached:  deps.Attached,
	}
}
