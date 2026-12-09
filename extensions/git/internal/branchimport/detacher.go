package branchimport

type Detacher interface {
	Detach(dir string) error
}
