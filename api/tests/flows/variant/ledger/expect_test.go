package ledger_test

import (
	"cmp"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func runExpectation(
	t *testing.T,
	body string,
	call invoke.Call,
) error {
	t.Helper()
	r := fakerig.New()
	r.Body = body
	job := playbook.Job(condition.VariantSteady, []script.Step{{Get: &call}}, []script.Check{{Stream: "x"}})
	return play.NewActor(daemon.V1, r).Execute(context.Background(), job)
}

func TestOrderedExpectationsRequireTheListInOrder(t *testing.T) {
	const body = `{"data":{"rows":[{"kind":"a"},{"kind":"b"},{"kind":"c"}],"n":1}}`
	tests := []struct {
		name    string
		ordered map[string]any
		wantErr error
	}{
		{name: "in order", ordered: map[string]any{"/rows": []any{map[string]any{"kind": "a"}, map[string]any{"kind": "c"}}}},
		{name: "out of order", ordered: map[string]any{"/rows": []any{map[string]any{"kind": "c"}, map[string]any{"kind": "a"}}}, wantErr: ledger.ErrUnexpected},
		{name: "missing", ordered: map[string]any{"/rows": []any{map[string]any{"kind": "z"}}}, wantErr: ledger.ErrUnexpected},
		{name: "not a list", ordered: map[string]any{"/n": []any{1}}, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runExpectation(t, body, invoke.Call{Action: "a", Ordered: tc.ordered})
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestExpectedPointersReachInsideArrays(t *testing.T) {
	const body = `{"data":{"rows":[{"kind":"say","seq":1},{"kind":"ask","seq":2}],"meta":{"n":3}}}`
	tests := []struct {
		name    string
		body    string
		expect  map[string]any
		wantErr error
	}{
		{name: "a predicate selects an element", body: body, expect: map[string]any{"/rows[kind=ask]/seq": 2}},
		{name: "a nested field", body: body, expect: map[string]any{"/meta/n": 3}},
		{name: "a wrong value", body: body, expect: map[string]any{"/rows[kind=ask]/seq": 1}, wantErr: ledger.ErrUnexpected},
		{name: "a pointer that finds nothing equals nothing", body: body, expect: map[string]any{"/rows[kind=none]/seq": 1}, wantErr: ledger.ErrUnexpected},
		{name: "a top-level array", body: `{"data":[{"id":"a"},{"id":"b"}]}`, expect: map[string]any{"/[id=b]/id": "b", "/1/id": "b"}},
		{name: "the whole array", body: `{"data":[1,2]}`, expect: map[string]any{"/": []any{1, 2}}},
		{name: "a plain key on an array", body: `{"data":[1,2]}`, expect: map[string]any{"rows": 1}, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runExpectation(t, tc.body, invoke.Call{Action: "a", Expect: tc.expect})
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestContainsMatchesSubsets(t *testing.T) {
	const body = `{"data":{"a":{"x":1,"y":[1,2,3]},"rows":[{"kind":"ask","seq":2,"extra":true},{"kind":"say"}]}}`
	tests := []struct {
		name     string
		contains map[string]any
		wantErr  error
	}{
		{name: "an object subset", contains: map[string]any{"a": map[string]any{"x": 1}}},
		{name: "an array subset in any order", contains: map[string]any{"/a/y": []any{3, 1}}},
		{name: "objects inside arrays", contains: map[string]any{"rows": []any{map[string]any{"kind": "ask", "seq": 2}}}},
		{name: "a scalar compares exactly", contains: map[string]any{"/a/x": 1}},
		{name: "a missing nested key", contains: map[string]any{"a": map[string]any{"z": 1}}, wantErr: ledger.ErrUnexpected},
		{name: "a missing array element", contains: map[string]any{"/a/y": []any{4}}, wantErr: ledger.ErrUnexpected},
		{name: "an object against a list", contains: map[string]any{"/a/y": map[string]any{"x": 1}}, wantErr: ledger.ErrUnexpected},
		{name: "a list against an object", contains: map[string]any{"a": []any{1}}, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runExpectation(t, body, invoke.Call{Action: "a", Contains: tc.contains})
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestExpectedValuesCompareAsJSON(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		expect  map[string]any
		wantErr error
	}{
		{name: "refusal body read whole", status: 404, body: `{"error":"gone"}`, expect: map[string]any{"status": 404, "/error": "gone"}},
		{name: "refusal body differing fails", status: 404, body: `{"error":"gone"}`, expect: map[string]any{"status": 404, "/error": "here"}, wantErr: ledger.ErrUnexpected},
		{name: "integer against float", body: `{"data":{"n":3}}`, expect: map[string]any{"n": 3}},
		{name: "nested object", body: `{"data":{"o":{"a":[1,2]}}}`, expect: map[string]any{"o": map[string]any{"a": []any{1, 2}}}},
		{name: "list order matters", body: `{"data":{"l":[1,2]}}`, expect: map[string]any{"l": []any{2, 1}}, wantErr: ledger.ErrUnexpected},
		{name: "not differing passes", body: `{"data":{"n":3}}`, expect: map[string]any{"n": map[string]any{"not": 4}}},
		{name: "not equal fails", body: `{"data":{"n":3}}`, expect: map[string]any{"n": map[string]any{"not": 3}}, wantErr: ledger.ErrUnexpected},
		{name: "string against number", body: `{"data":{"n":3}}`, expect: map[string]any{"n": "3"}, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Body = tc.body
			r.Status = cmp.Or(tc.status, r.Status)
			step := script.Step{Get: &invoke.Call{Action: "a", Expect: tc.expect}}
			job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})
			err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
