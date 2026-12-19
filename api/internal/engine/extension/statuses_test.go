package extension_test

import (
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ ext.Statuses = (*extension.Statuses)(nil)

func TestStatusesMapTheEngineStatus(t *testing.T) {
	tests := []struct {
		name  string
		calls int
		want  domainextension.Status
	}{
		{"an extension that never ran", 0, domainextension.Status{CacheEntries: 3}},
		{"an extension that served calls", 2, domainextension.Status{Instances: 1, MemoryBytes: 4096, Calls: 2, CacheEntries: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, tt.calls))

			status, err := extension.NewStatuses(r.ext).Status(demoID)

			require.NoError(t, err)
			status.P50Millis, status.P95Millis = 0, 0
			require.Equal(t, tt.want, status)
		})
	}
}
