package extension

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const cacheFailure = "extension: status of %s: compile cache: %w"

type Status struct {
	Instances    int
	Memory       uint64
	Calls        uint64
	Timeouts     uint64
	Crashes      uint64
	CacheEntries int
	LastLimit    string
	P50          time.Duration
	P95          time.Duration
}

func (e *Extension) Status(
	id extension.ID,
) (
	status Status,
	err error,
) {
	entries, err := e.wasm.CacheEntries()
	if err != nil {
		return status, fmt.Errorf(cacheFailure, id, err)
	}
	crash := e.containment.Status(id).Counters
	status = Status{
		Calls:        crash.Calls,
		Timeouts:     crash.Timeouts,
		Crashes:      crash.Crashes,
		CacheEntries: entries,
		LastLimit:    string(crash.LastLimit),
	}
	status.P50, status.P95 = e.containment.Latency(id)
	status.Instances, status.Memory = e.hosts.usage(id)
	return status, nil
}
