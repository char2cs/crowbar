package model

type SlashCatalog struct {
	ProviderID   string
	Completeness string
	Items        []SlashCatalogItem
	Warnings     []string
}
