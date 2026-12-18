package placementsfix

type write[T any] struct {
	id  string
	doc T
}

func (w write[T]) AggregateID() string { return w.id }

func (w write[T]) EventName() string { return "legacy.written" }

func (w write[T]) ShouldSnapshot() bool { return false }

func (w write[T]) Validate(*T) error { return nil }

func (w write[T]) EmitEvent(*T) T { return w.doc }
