package health

import "time"

type Status struct {
	Instances    int
	Memory       uint64
	Calls        uint64
	Timeouts     uint64
	Crashes      uint64
	CacheEntries int
	DeniedGrants int
	LastLimit    string
	P50          time.Duration
	P95          time.Duration
}
