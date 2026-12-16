package conform

type Catalog interface {
	Sources() ([]Source, error)
	EmbeddedSource(id string) (Source, bool)
}
