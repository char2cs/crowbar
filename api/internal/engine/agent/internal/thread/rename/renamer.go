package rename

type Renamer struct {
	deps Deps
}

func New(
	deps Deps,
) *Renamer {
	return &Renamer{deps: deps}
}
