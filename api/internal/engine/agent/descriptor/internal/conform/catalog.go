package conform

type Catalog interface {
	Sources() ([]Source, error)
	SourceFor(id string) (Source, bool)
	EmbeddedSource(id string) (Source, bool)
}
