package recovery

func New(
	deps Deps,
) Recover {
	return recovering{
		thread:    deps.Thread,
		reconcile: deps.Reconcile,
		moves:     deps.Moves,
		prompt:    deps.Prompt,
		records:   deps.Records,
		parked:    deps.Parked,
	}
}
