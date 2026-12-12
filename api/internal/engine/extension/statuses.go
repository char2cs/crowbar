package extension

import "github.com/char2cs/crowbar/api/internal/domain"

type Statuses struct {
	extension *Extension
}

func NewStatuses(
	extension *Extension,
) *Statuses {
	return &Statuses{extension: extension}
}

func (s *Statuses) Status(
	id domain.ExtensionID,
) (
	view domain.ExtensionStatus,
	err error,
) {
	status, err := s.extension.Status(id)
	if err != nil {
		return view, err
	}
	return domain.ExtensionStatus{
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
