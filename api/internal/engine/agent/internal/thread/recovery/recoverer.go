package recovery

type Recoverer struct {
	deps Deps
}

func New(
	deps Deps,
) *Recoverer {
	return &Recoverer{deps: deps}
}
