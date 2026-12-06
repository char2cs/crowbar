package event

type Signal struct {
	Name     Name
	Target   string
	Revision uint64
}
