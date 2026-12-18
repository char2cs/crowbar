package create

type Creator struct {
	deps Deps
}

func New(
	deps Deps,
) *Creator {
	return &Creator{deps: deps}
}
