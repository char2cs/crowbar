package view

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type statuses struct {
	status func(
		id domain.ExtensionID,
	) (
		model.Status,
		error,
	)
}

func NewStatuses(
	status func(
		id domain.ExtensionID,
	) (
		model.Status,
		error,
	),
) interface {
	Status(
		id domain.ExtensionID,
	) (
		domain.ExtensionStatus,
		error,
	)
} {
	return &statuses{status: status}
}

func (s *statuses) Status(
	id domain.ExtensionID,
) (
	view domain.ExtensionStatus,
	err error,
) {
	held, err := s.status(id)
	if err != nil {
		return view, err
	}
	return domain.ExtensionStatus{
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
