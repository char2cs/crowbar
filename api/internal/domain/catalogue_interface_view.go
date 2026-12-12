package domain

type CatalogueInterfaceView struct {
	Interface string               `json:"interface"`
	Version   string               `json:"version"`
	Provider  string               `json:"provider"`
	Available bool                 `json:"available"`
	Functions []string             `json:"functions"`
	Events    []CatalogueEventView `json:"events"`
}
