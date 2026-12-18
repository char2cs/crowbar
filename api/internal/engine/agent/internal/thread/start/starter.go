package start

type Starter struct {
	deps Deps
}

func New(
	deps Deps,
) *Starter {
	return &Starter{deps: deps}
}
