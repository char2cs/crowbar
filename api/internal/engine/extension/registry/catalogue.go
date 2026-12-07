package registry

type Catalogue struct {
	Revision   uint64
	Interfaces []Provision
}
