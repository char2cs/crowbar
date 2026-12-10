package model

type ProviderSlashCatalogView struct {
	ProviderID   string                  `json:"providerId"`
	Completeness string                  `json:"completeness"`
	Items        []ProviderSlashItemView `json:"items"`
	Warnings     []string                `json:"warnings"`
}
