package view

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
)

type statuses struct {
	status func(
		id extension.ID,
	) (
		health.Status,
		error,
	)
}

func NewStatuses(
	status func(
		id extension.ID,
	) (
		health.Status,
		error,
	),
) interface {
	Status(
		id extension.ID,
	) (
		extension.Status,
		error,
	)
} {
	return &statuses{status: status}
}

func (s *statuses) Status(
	id extension.ID,
) (
	view extension.Status,
	err error,
) {
	held, err := s.status(id)
	if err != nil {
		return view, err
	}
	return extension.Status{
		Instances:    held.Instances,
		MemoryBytes:  held.Memory,
		Calls:        held.Calls,
		Timeouts:     held.Timeouts,
		Crashes:      held.Crashes,
		CacheEntries: held.CacheEntries,
		LastLimit:    held.LastLimit,
		P50Millis:    held.P50.Milliseconds(),
		P95Millis:    held.P95.Milliseconds(),
	}, nil
}
