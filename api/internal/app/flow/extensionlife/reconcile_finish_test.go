package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestReconcileDecidesFromTheDesiredStateAndState(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		record registry.Record
		want   []string
	}{
		{name: "uninstalling", record: registry.Record{ID: "x", Desired: "uninstalling", State: "off"}, want: []string{"uninstall x"}},
		{name: "disabled but idle", record: registry.Record{ID: "x", Desired: "disabled", State: "idle"}, want: []string{"disable x"}},
		{name: "disabled but running", record: registry.Record{ID: "x", Desired: "disabled", State: "running"}, want: []string{"disable x"}},
		{name: "disabled but backing off", record: registry.Record{ID: "x", Desired: "disabled", State: "backoff"}, want: []string{"disable x"}},
		{name: "disabled but crashed", record: registry.Record{ID: "x", Desired: "disabled", State: "crashed"}, want: []string{"disable x"}},
		{name: "disabled and off", record: registry.Record{ID: "x", Desired: "disabled", State: "off"}},
		{name: "disabled and queue-failed", record: registry.Record{ID: "x", Desired: "disabled", State: "queue-failed"}},
		{name: "disabled and needs newer", record: registry.Record{ID: "x", Desired: "disabled", State: "needs-newer-crowbar"}},
		{name: "enabled", record: registry.Record{ID: "x", Desired: "enabled", State: "idle"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newReconcileRig()
			setup.records.records = []registry.Record{tt.record}

			require.NoError(t, setup.reconciler().Reconcile(context.Background()))

			assert.Equal(t, append([]string{"sweep", "drain"}, tt.want...), setup.journal.steps)
		})
	}
}

func TestReconcileReportsAFailedDisable(t *testing.T) {
	t.Parallel()
	setup := newReconcileRig()
	setup.power.fail = errBoom
	setup.records.records = []registry.Record{{ID: "x", Desired: "disabled", State: "idle"}}

	require.ErrorIs(t, setup.reconciler().Reconcile(context.Background()), errBoom)
}
