package crash

type Counters struct {
	Calls     uint64
	Timeouts  uint64
	Crashes   uint64
	LastLimit Limit
}
