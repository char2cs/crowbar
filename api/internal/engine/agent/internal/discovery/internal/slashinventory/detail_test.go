package slashinventory_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const oneEnabledPlugin = `[{"id":"a@x","enabled":true}]`

type detailCase struct {
	name     string
	details  string
	err      error
	wantErr  error
	wantWarn string
	wantLen  int
}

func runDetailCase(
	t *testing.T,
	tc detailCase,
) {
	t.Helper()
	errs := map[string]error{}
	if tc.err != nil {
		errs["plugin details a@x"] = tc.err
	}
	exec := &scriptedExecutor{
		replies: map[string]string{
			"plugin list --json": oneEnabledPlugin,
			"plugin details a@x": tc.details,
		},
		errs: errs,
	}

	got, err := slashProbe(t, descriptorWith(inventorySpec()), exec)

	if tc.wantErr != nil {
		assert.ErrorIs(t, err, tc.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Contains(t, strings.Join(got.Warnings, "|"), tc.wantWarn)
	assert.Len(t, labelsOfKind(got, "skill"), tc.wantLen)
}

func TestSlashDetail_Probe_DegradesOrFailsPerDetailResult(t *testing.T) {
	tests := []detailCase{
		{name: "a failed detail degrades to a warning", err: errors.New("exit status 1"), wantWarn: "could not be inspected"},
		{
			name:     "an unrecognised detail shape is a warning",
			details:  "something else entirely",
			wantWarn: "returned an unrecognized component inventory",
		},
		{name: "an empty skills inventory contributes nothing", details: "Component inventory\n  Skills (0)\n"},
		{name: "an output limit fails the whole probe", err: capture.ErrProbeOutputLimit, wantErr: capture.ErrProbeOutputLimit},
		{
			name:    "an unavailable command fails the whole probe",
			err:     capture.ErrProbeCommandUnavailable,
			wantErr: capture.ErrProbeCommandUnavailable,
		},
		{name: "a detail with skills yields them", details: "Component inventory\n  Skills (2)  one, two\n", wantLen: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runDetailCase(t, tc)
		})
	}
}

func TestSlashDetail_Probe_TruncatesToTheItemCeilingAndSaysSo(t *testing.T) {
	spec := inventorySpec()
	spec.MaxItems = 2
	exec := &scriptedExecutor{replies: map[string]string{
		"plugin list --json": oneEnabledPlugin,
		"plugin details a@x": "Component inventory\n  Skills (4)  one, two, three, four\n",
	}}

	got, err := slashProbe(t, descriptorWith(spec), exec)

	require.NoError(t, err)
	assert.Len(t, labelsOfKind(got, "skill"), 2)
	assert.Contains(t, strings.Join(got.Warnings, "|"), "truncated")
}
