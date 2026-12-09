package folder

type Stored struct {
	ID       string
	Rev      uint64
	Detached bool
	Spec     Spec
}
