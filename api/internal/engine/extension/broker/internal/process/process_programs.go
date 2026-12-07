package process

type processPrograms interface {
	Program(name string) (path string)
	Recover(name string) (changed bool)
}
