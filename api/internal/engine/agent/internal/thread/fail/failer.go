package fail

type Failer struct {
	deps Deps
}

func New(
	deps Deps,
) *Failer {
	return &Failer{deps: deps}
}
