package view

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
)

type statuses struct {
	registry read.Registry
}

func NewStatuses(
	registry read.Registry,
) interface {
	Status(
		id extension.ID,
	) (
		extension.Status,
		error,
	)
} {
	return &statuses{registry: registry}
}

func (s *statuses) Status(
	id extension.ID,
) (
	view extension.Status,
	err error,
) {
	held, err := s.registry.Status(id)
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
		DeniedGrants: held.DeniedGrants,
		LastLimit:    held.LastLimit,
		P50Millis:    held.P50.Milliseconds(),
		P95Millis:    held.P95.Milliseconds(),
	}, nil
}
