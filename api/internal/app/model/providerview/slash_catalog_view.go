package providerview

type SlashCatalogView struct {
	ProviderID   string          `json:"providerId"`
	Completeness string          `json:"completeness"`
	Items        []SlashItemView `json:"items"`
	Warnings     []string        `json:"warnings"`
}
