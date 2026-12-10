package provider

type Usecase struct {
	Catalog     Catalog
	Selection   Selection
	Manifest    Manifest
	Descriptors Descriptors
	Slash       Slash
}
