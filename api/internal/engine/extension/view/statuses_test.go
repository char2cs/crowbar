package view_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

var _ ext.Statuses = view.NewStatuses(nil)

type statusCase struct {
	name    string
	held    model.Status
	failure error
	want    domain.ExtensionStatus
}

func TestStatusesStatus(t *testing.T) {
	tests := []statusCase{
		{"an extension that never ran", model.Status{CacheEntries: 3}, nil, domain.ExtensionStatus{CacheEntries: 3}},
		{
			"an extension that served calls",
			model.Status{Instances: 1, Memory: 4096, Calls: 2, Timeouts: 1, Crashes: 1, CacheEntries: 3, LastLimit: "memory", P50: 1500 * time.Microsecond, P95: 2 * time.Second},
			nil,
			domain.ExtensionStatus{Instances: 1, MemoryBytes: 4096, Calls: 2, Timeouts: 1, Crashes: 1, CacheEntries: 3, LastLimit: "memory", P50Millis: 1, P95Millis: 2000},
		},
		{"a failing status", model.Status{Calls: 9}, errors.New("refused"), domain.ExtensionStatus{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c statusCase) check(t *testing.T) {
	statuses := view.NewStatuses(func(
		domain.ExtensionID,
	) (
		model.Status,
		error,
	) {
		return c.held, c.failure
	})

	got, err := statuses.Status("demo")

	require.ErrorIs(t, err, c.failure)
	require.Equal(t, c.want, got)
}
