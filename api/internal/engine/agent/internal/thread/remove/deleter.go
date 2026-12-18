package remove

type Deleter struct {
	deps Deps
}

func New(
	deps Deps,
) *Deleter {
	return &Deleter{deps: deps}
}
