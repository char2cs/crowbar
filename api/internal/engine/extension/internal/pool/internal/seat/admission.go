package seat

type Admission struct {
	Member *Member
	Waiter *Waiter
	Delay  bool
}
