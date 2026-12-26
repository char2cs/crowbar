package thread

func New(
	deps Deps,
) Reader {
	return reading{
		thread:  deps.Thread,
		records: deps.Records,
		running: deps.Running,
		offset:  deps.Offset,
	}
}
