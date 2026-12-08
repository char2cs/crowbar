package pool

type admission struct {
	member *member
	waiter *waiter
	fresh  bool
	delay  bool
}
