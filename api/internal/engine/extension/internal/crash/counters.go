package crash

type Counters struct {
	DeniedGrants int
	Calls        uint64
	Timeouts     uint64
	Crashes      uint64
	LastLimit    Limit
}
