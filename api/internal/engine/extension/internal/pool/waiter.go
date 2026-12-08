package pool

type waiter struct {
	ready chan *member
}

func newWaiter() *waiter {
	return &waiter{ready: make(chan *member, 1)}
}
