package seat

type Waiter struct {
	Ready chan *Member
}

func NewWaiter() *Waiter {
	return &Waiter{Ready: make(chan *Member, 1)}
}
