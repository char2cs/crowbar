package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type stepIDCase struct {
	name    string
	source  string
	wantIDs []string
	wantErr error
}

func checkStepIDs(
	t *testing.T,
	tc stepIDCase,
) {
	t.Helper()
	parsed, err := scenario.Parse([]byte(tc.source))
	require.ErrorIs(t, err, tc.wantErr)
	if tc.wantErr != nil {
		return
	}
	var ids []string
	for _, step := range parsed.When {
		ids = append(ids, step.ID)
	}
	require.Equal(t, tc.wantIDs, ids)
}

func TestParseAssignsAndChecksStepIDs(t *testing.T) {
	const head = "id: UF-ONB-01\nsurfaces: [api, cli]\n"
	tests := []stepIDCase{
		{
			name:    "defaults are numbered from one",
			source:  head + "variants: [steady, engine-kill9-step-2]\nwhen:\n  - get: {action: a}\n  - post: {action: b}\nthen:\n  - get: {action: c}\n",
			wantIDs: []string{"step-1", "step-2"},
		},
		{
			name:    "explicit ids are kept",
			source:  head + "variants: [engine-kill9-made]\nwhen:\n  - id: made\n    post: {action: a}\n  - get: {action: b}\nthen:\n  - get: {action: c}\n",
			wantIDs: []string{"made", "step-2"},
		},
		{
			name:    "a kill9 variant naming no step lists the steps",
			source:  head + "variants: [engine-kill9-ghost]\nwhen:\n  - id: made\n    post: {action: a}\nthen:\n  - get: {action: c}\n",
			wantErr: scenario.ErrUnknownStep,
		},
		{
			name:    "a shutdown variant naming no step lists the steps",
			source:  head + "variants: [engine-shutdown-ghost]\nwhen:\n  - id: made\n    post: {action: a}\nthen:\n  - get: {action: c}\n",
			wantErr: scenario.ErrUnknownStep,
		},
		{
			name:    "a shutdown variant naming a step is accepted",
			source:  head + "variants: [engine-shutdown-made]\nwhen:\n  - id: made\n    post: {action: a}\nthen:\n  - get: {action: c}\n",
			wantIDs: []string{"made"},
		},
		{
			name:    "an id used twice",
			source:  head + "when:\n  - id: x\n    post: {action: a}\n  - id: x\n    get: {action: b}\nthen:\n  - get: {action: c}\n",
			wantErr: scenario.ErrDuplicateStepID,
		},
		{
			name:    "an explicit id that collides with a default",
			source:  head + "when:\n  - get: {action: a}\n  - id: step-1\n    get: {action: b}\nthen:\n  - get: {action: c}\n",
			wantErr: scenario.ErrDuplicateStepID,
		},
		{
			name:    "a host that given does not declare",
			source:  head + "when:\n  - host: far\n    get: {action: a}\nthen:\n  - get: {action: c}\n",
			wantErr: scenario.ErrUnknownHost,
		},
		{
			name:    "a check on a host that given does not declare",
			source:  head + "when:\n  - get: {action: a}\nthen:\n  - host: far\n    get: {action: c}\n",
			wantErr: scenario.ErrUnknownHost,
		},
		{
			name:    "a declared host",
			source:  head + "given:\n  - hosts: [{name: far, tls: true}]\nwhen:\n  - host: far\n    get: {action: a}\nthen:\n  - get: {action: c}\n",
			wantIDs: []string{"step-1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkStepIDs(t, tc)
		})
	}
}
