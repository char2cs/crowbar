package slash

type Catalog struct {
	ProviderID   string
	Completeness string
	Items        []CatalogItem
	Warnings     []string
}
