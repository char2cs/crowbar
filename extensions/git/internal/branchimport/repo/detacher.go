package repo

type Detacher interface {
	Detach(dir string) error
}
