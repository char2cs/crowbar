package process

type resolver interface {
	Program(name string) (path string)
	Recover(name string) (changed bool)
}
