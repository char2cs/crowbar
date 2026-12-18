package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type treeCase struct {
	name     string
	variant  scenario.Variant
	sequence []string
	wantErr  error
	wantOps  []string
}

func TestExtOffKeepsTheTreeListedAndOpenable(t *testing.T) {
	const spaces = `{"data":[{"id":"s1"}]}`
	const threads = `{"data":[{"id":"t1"}]}`
	tests := []treeCase{
		{
			name:     "an unchanged tree opens every thread",
			variant:  scenario.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":1}}`, threads},
			wantOps:  []string{"resolve:thread.get", "do:/thread.get"},
		},
		{
			name:     "advancing stream offsets are not a tree change",
			variant:  scenario.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1,"offsets":{"threads":0}}}`, threads, spaces, `{"data":{"rows":1,"offsets":{"threads":3}}}`, threads},
			wantOps:  []string{"resolve:thread.get", "do:/thread.get"},
		},
		{
			name:     "no space to compare",
			variant:  scenario.VariantExtOff,
			sequence: []string{`{"data":[]}`},
			wantErr:  variant.ErrEmptyTree,
		},
		{
			name:     "a tree that changed when the extension went off",
			variant:  scenario.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":2}}`, threads},
			wantErr:  variant.ErrTreeChanged,
		},
		{
			name:     "a tree that changed when it came back on",
			variant:  scenario.VariantExtOnAfterOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":3}}`, threads},
			wantErr:  variant.ErrTreeChanged,
		},
		{
			name:     "a refused call that changed the tree",
			variant:  scenario.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, `{"data":{}}`, spaces, `{"data":{"rows":1}}`, threads, `{"data":{}}`, spaces, `{"data":{"rows":1}}`, threads},
			wantErr:  variant.ErrTreeChanged,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func (tc treeCase) run(t *testing.T) {
	r := newRig()
	r.sequence = tc.sequence
	action := "a"
	if tc.variant == scenario.VariantExtOff {
		action = "git.a"
		r.replies["/git.a"] = client.Response{Status: 503, Body: []byte(`{"success":false,"error":"git is off","code":"unavailable"}`)}
	}
	job := jobOf(tc.variant, []scenario.Step{post(action)}, []scenario.Check{{Stream: "x"}})
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, tc.wantErr)
	require.Subset(t, r.ops(), tc.wantOps)
}
