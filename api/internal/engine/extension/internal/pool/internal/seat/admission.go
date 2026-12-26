package seat

type Admission struct {
	Member *Member
	Waiter *Waiter
	Fresh  bool
	Delay  bool
}
