package registry

type Conns[C Conn] struct {
	Lookup[C]
	Sweep
}

func NewConns[C Conn]() Conns[C] {
	registry := &tracking[C]{}
	return Conns[C]{Lookup: registry, Sweep: registry}
}
