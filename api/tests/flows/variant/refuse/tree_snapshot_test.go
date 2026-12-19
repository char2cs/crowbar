package refuse_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

type treeCase struct {
	name     string
	variant  condition.Variant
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
			variant:  condition.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":1}}`, threads},
			wantOps:  []string{"resolve:thread.get", "do:/thread.get"},
		},
		{
			name:     "advancing stream offsets are not a tree change",
			variant:  condition.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1,"offsets":{"threads":0}}}`, threads, spaces, `{"data":{"rows":1,"offsets":{"threads":3}}}`, threads},
			wantOps:  []string{"resolve:thread.get", "do:/thread.get"},
		},
		{
			name:     "no space to compare",
			variant:  condition.VariantExtOff,
			sequence: []string{`{"data":[]}`},
			wantErr:  refuse.ErrEmptyTree,
		},
		{
			name:     "a tree that changed when the extension went off",
			variant:  condition.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":2}}`, threads},
			wantErr:  refuse.ErrTreeChanged,
		},
		{
			name:     "a tree that changed when it came back on",
			variant:  condition.VariantExtOnAfterOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":3}}`, threads},
			wantErr:  refuse.ErrTreeChanged,
		},
		{
			name:     "a refused call that changed the tree",
			variant:  condition.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, `{"data":{}}`, spaces, `{"data":{"rows":1}}`, threads, `{"data":{}}`, spaces, `{"data":{"rows":1}}`, threads},
			wantErr:  refuse.ErrTreeChanged,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func (tc treeCase) run(t *testing.T) {
	r := fakerig.New()
	r.Sequence = tc.sequence
	action := "a"
	if tc.variant == condition.VariantExtOff {
		action = "git.a"
		r.Replies["/git.a"] = client.Response{Status: 503, Body: []byte(`{"success":false,"error":"git is off","code":"unavailable"}`)}
	}
	job := playbook.Job(tc.variant, []script.Step{playbook.Post(action)}, []script.Check{{Stream: "x"}})
	err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, tc.wantErr)
	require.Subset(t, r.Ops(), tc.wantOps)
}
