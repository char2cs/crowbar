package mover

type Mover struct {
	deps Deps
}

func New(
	deps Deps,
) *Mover {
	return &Mover{deps: deps}
}
