package settings

type Setter struct {
	deps Deps
}

func New(
	deps Deps,
) *Setter {
	return &Setter{deps: deps}
}
