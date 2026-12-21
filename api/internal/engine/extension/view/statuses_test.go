package view_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

var _ ext.Statuses = view.NewStatuses(nil)

type statusCase struct {
	name    string
	held    health.Status
	failure error
	want    extension.Status
}

func TestStatusesStatus(t *testing.T) {
	tests := []statusCase{
		{"an extension that never ran", health.Status{CacheEntries: 3}, nil, extension.Status{CacheEntries: 3}},
		{
			"an extension that served calls",
			health.Status{Instances: 1, Memory: 4096, Calls: 2, Timeouts: 1, Crashes: 1, CacheEntries: 3, LastLimit: "memory", P50: 1500 * time.Microsecond, P95: 2 * time.Second},
			nil,
			extension.Status{Instances: 1, MemoryBytes: 4096, Calls: 2, Timeouts: 1, Crashes: 1, CacheEntries: 3, LastLimit: "memory", P50Millis: 1, P95Millis: 2000},
		},
		{"a failing status", health.Status{Calls: 9}, errors.New("refused"), extension.Status{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c statusCase) check(t *testing.T) {
	statuses := view.NewStatuses(func(
		extension.ID,
	) (
		health.Status,
		error,
	) {
		return c.held, c.failure
	})

	got, err := statuses.Status("demo")

	require.ErrorIs(t, err, c.failure)
	require.Equal(t, c.want, got)
}
