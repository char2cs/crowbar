package seat

type Waiter struct {
	Kind  string
	Ready chan *Member
}

func NewWaiter(
	kind string,
) *Waiter {
	return &Waiter{Kind: kind, Ready: make(chan *Member, 1)}
}
