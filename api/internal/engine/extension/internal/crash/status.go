package crash

type Status struct {
	State    State
	Reason   string
	Stopped  map[string]string
	Counters Counters
}
