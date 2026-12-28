package report

type Catalog interface {
	Sources() ([]Source, error)
	EmbeddedSource(id string) (Source, bool)
	Custom(id string) bool
}
