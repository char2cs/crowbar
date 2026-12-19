package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Statuses struct {
	extension *Extension
}

func NewStatuses(
	extension *Extension,
) *Statuses {
	return &Statuses{extension: extension}
}

func (s *Statuses) Status(
	id extension.ID,
) (
	view extension.Status,
	err error,
) {
	status, err := s.extension.Status(id)
	if err != nil {
		return view, err
	}
	return extension.Status{
		Instances:    status.Instances,
		MemoryBytes:  status.Memory,
		Calls:        status.Calls,
		Timeouts:     status.Timeouts,
		Crashes:      status.Crashes,
		CacheEntries: status.CacheEntries,
		LastLimit:    status.LastLimit,
		P50Millis:    status.P50.Milliseconds(),
		P95Millis:    status.P95.Milliseconds(),
	}, nil
}
