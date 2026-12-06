package witbind

type witOrderer[T comparable] struct {
	deps     func(T) []T
	members  map[T]bool
	visiting map[T]bool
	done     map[T]bool
	ordered  []T
}

func witOrder[T comparable](
	items []T,
	deps func(T) []T,
) (
	ordered []T,
	cyclic bool,
) {
	orderer := &witOrderer[T]{
		deps:     deps,
		members:  make(map[T]bool, len(items)),
		visiting: make(map[T]bool),
		done:     make(map[T]bool),
	}
	for _, item := range items {
		orderer.members[item] = true
	}
	for _, item := range items {
		if orderer.visit(item) {
			return nil, true
		}
	}
	return orderer.ordered, false
}

func (o *witOrderer[T]) visit(item T) (cyclic bool) {
	if o.done[item] || !o.members[item] {
		return false
	}
	if o.visiting[item] {
		return true
	}
	o.visiting[item] = true
	for _, dep := range o.deps(item) {
		if o.visit(dep) {
			return true
		}
	}
	o.done[item] = true
	o.ordered = append(o.ordered, item)
	return false
}
