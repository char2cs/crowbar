package variant_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func requestsOf(
	r *rig,
	action string,
) int {
	return len(slices.DeleteFunc(r.ops(), func(op string) bool { return op != "do:/"+action }))
}

func TestGetUntilReadsAgainUntilTheExpectationHolds(t *testing.T) {
	tests := []struct {
		name      string
		sequence  []string
		deadline  time.Duration
		wantReads int
		wantErr   error
	}{
		{name: "holds at once", sequence: []string{`{"data":{"state":"ready"}}`}, deadline: time.Minute, wantReads: 1},
		{name: "holds on the third read", sequence: []string{`{"data":{"state":"a"}}`, `{"data":{"state":"b"}}`, `{"data":{"state":"ready"}}`}, deadline: time.Minute, wantReads: 3},
		{name: "never holds", deadline: time.Millisecond, wantErr: variant.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.body = `{"data":{"state":"pending"}}`
			r.sequence = tc.sequence
			until := &scenario.GetUntil{
				Call:     scenario.Call{Action: "thread.get", Expect: map[string]any{"state": "ready"}},
				Deadline: tc.deadline,
			}
			err := playSteps(r, []scenario.Step{{GetUntil: until}})
			requireReads(t, r, err, tc.wantErr, tc.wantReads)
		})
	}
}

func TestGetUntilCapturesTheResponseThatHeld(t *testing.T) {
	r := newRig()
	r.sequence = []string{`{"data":{"id":"old","state":"pending"}}`, `{"data":{"id":"new","state":"ready"}}`}
	until := &scenario.GetUntil{
		Call:     scenario.Call{Action: "thread.get", Expect: map[string]any{"state": "ready"}},
		Deadline: time.Minute,
	}
	steps := []scenario.Step{
		{GetUntil: until, Capture: map[string]string{"made": "/id"}},
		{Post: &scenario.Call{Action: "second", Args: map[string]any{"id": "${made}"}}},
	}
	require.NoError(t, playSteps(r, steps))
	require.Equal(t, map[string]any{"id": "new"}, r.args["second"])
}

func TestGetUntilStopsOnATransportFailure(t *testing.T) {
	r := newRig()
	r.failOn["do:/thread.get"] = errBoom
	until := &scenario.GetUntil{
		Call:     scenario.Call{Action: "thread.get", Expect: map[string]any{"state": "ready"}},
		Deadline: time.Minute,
	}
	require.ErrorIs(t, playSteps(r, []scenario.Step{{GetUntil: until}}), errBoom)
	require.Equal(t, 1, requestsOf(r, "thread.get"))
}

func requireReads(
	t *testing.T,
	r *rig,
	err error,
	wantErr error,
	wantReads int,
) {
	t.Helper()
	require.ErrorIs(t, err, wantErr)
	if wantErr == nil {
		require.Equal(t, wantReads, requestsOf(r, "thread.get"))
	}
}
