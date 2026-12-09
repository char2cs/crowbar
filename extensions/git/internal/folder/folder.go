package folder

type Folder struct {
	ID       string
	Rev      uint64
	Detached bool
	Spec     Spec
}
