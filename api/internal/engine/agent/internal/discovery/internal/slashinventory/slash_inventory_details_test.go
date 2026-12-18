package slashinventory_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type inventoryRowsCase struct {
	name     string
	list     string
	wantErr  error
	wantWarn string
	noCall   string
	maxItems int
}

func runInventoryRowsCase(
	t *testing.T,
	tc inventoryRowsCase,
) {
	t.Helper()
	spec := inventorySpec()
	if tc.maxItems > 0 {
		spec.MaxItems = tc.maxItems
	}
	exec := &scriptedExecutor{replies: map[string]string{
		"plugin list --json": tc.list,
		"plugin details a@x": claudeSuperpowersDetails,
	}}

	got, err := slashProbe(t, descriptorWith(spec), exec)

	if tc.wantErr != nil {
		assert.ErrorIs(t, err, tc.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Contains(t, strings.Join(got.Warnings, "|"), tc.wantWarn)
	if tc.noCall != "" {
		assert.False(t, exec.called(tc.noCall))
	}
}

func TestSlashInventory_Probe_ReadsTheRowsOfAnInventory(t *testing.T) {
	tests := []inventoryRowsCase{
		{name: "non-JSON output is malformed", list: "nope", wantErr: capture.ErrCatalogMalformedOutput},
		{name: "rows that are not objects are malformed", list: `["nope"]`, wantErr: capture.ErrCatalogMalformedOutput},
		{
			name:     "malformed rows are omitted with a warning",
			list:     `[{"id":"-dashy@x","enabled":true},{"id":"","enabled":true},"nope"]`,
			wantWarn: "malformed provider inventory rows",
		},
		{
			name:     "rows beyond the expansion ceiling are not inspected",
			list:     `[{"id":"a@x","enabled":true},{"id":"b@x","enabled":true}]`,
			maxItems: 1,
			wantWarn: "safe expansion limit",
			noCall:   "plugin details b@x",
		},
		{name: "disabled rows are not inspected", list: `[{"id":"a@x","enabled":false}]`, noCall: "plugin details a@x"},
		{name: "an empty inventory is an empty menu", list: `[]`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runInventoryRowsCase(t, tc)
		})
	}
}
