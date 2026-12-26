package submission

type Target[D any] struct {
	Descriptor D
	Cwd        string
}
