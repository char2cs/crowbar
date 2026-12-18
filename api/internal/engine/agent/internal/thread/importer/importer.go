package importer

type Importer struct {
	deps Deps
}

func New(
	deps Deps,
) *Importer {
	return &Importer{deps: deps}
}
