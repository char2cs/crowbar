package request_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

func requestsOf(
	r *fakerig.Rig,
	action string,
) int {
	return len(slices.DeleteFunc(r.Ops(), func(op string) bool { return op != "do:/"+action }))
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
		{name: "never holds", deadline: time.Millisecond, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Body = `{"data":{"state":"pending"}}`
			r.Sequence = tc.sequence
			until := &invoke.GetUntil{
				Call:     invoke.Call{Action: "thread.get", Expect: map[string]any{"state": "ready"}},
				Deadline: tc.deadline,
			}
			err := fakerig.PlaySteps(r, []script.Step{{GetUntil: until}})
			requireReads(t, r, err, tc.wantErr, tc.wantReads)
		})
	}
}

func TestGetUntilCapturesTheResponseThatHeld(t *testing.T) {
	r := fakerig.New()
	r.Sequence = []string{`{"data":{"id":"old","state":"pending"}}`, `{"data":{"id":"new","state":"ready"}}`}
	until := &invoke.GetUntil{
		Call:     invoke.Call{Action: "thread.get", Expect: map[string]any{"state": "ready"}},
		Deadline: time.Minute,
	}
	steps := []script.Step{
		{GetUntil: until, Capture: map[string]string{"made": "/id"}},
		{Post: &invoke.Call{Action: "second", Args: map[string]any{"id": "${made}"}}},
	}
	require.NoError(t, fakerig.PlaySteps(r, steps))
	require.Equal(t, map[string]any{"id": "new"}, r.Args["second"])
}

func TestGetUntilStopsOnATransportFailure(t *testing.T) {
	r := fakerig.New()
	r.FailOn["do:/thread.get"] = boom.Err
	until := &invoke.GetUntil{
		Call:     invoke.Call{Action: "thread.get", Expect: map[string]any{"state": "ready"}},
		Deadline: time.Minute,
	}
	require.ErrorIs(t, fakerig.PlaySteps(r, []script.Step{{GetUntil: until}}), boom.Err)
	require.Equal(t, 1, requestsOf(r, "thread.get"))
}

func requireReads(
	t *testing.T,
	r *fakerig.Rig,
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
