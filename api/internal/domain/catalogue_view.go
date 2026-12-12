package domain

type CatalogueView struct {
	Revision   uint64                   `json:"revision"`
	Interfaces []CatalogueInterfaceView `json:"interfaces"`
}
