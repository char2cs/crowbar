package extension

type Status struct {
	Instances    int    `json:"instances"`
	MemoryBytes  uint64 `json:"memoryBytes"`
	Calls        uint64 `json:"calls"`
	Timeouts     uint64 `json:"timeouts"`
	Crashes      uint64 `json:"crashes"`
	CacheEntries int    `json:"cacheEntries"`
	DeniedGrants int    `json:"deniedGrants"`
	LastLimit    string `json:"lastLimit"`
	P50Millis    int64  `json:"p50Ms"`
	P95Millis    int64  `json:"p95Ms"`
}
