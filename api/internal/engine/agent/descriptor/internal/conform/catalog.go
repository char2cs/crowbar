package conform

type Catalog interface {
	Sources(homeDir string) ([]Source, error)

	SourceFor(
		homeDir string,
		id string,
	) (Source, bool)

	EmbeddedSource(id string) (Source, bool)
}
