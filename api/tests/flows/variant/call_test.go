package variant_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestCLICallExpectations(t *testing.T) {
	tests := []struct {
		name    string
		result  client.CLIResult
		call    scenario.CLICall
		wantErr error
	}{
		{name: "exit zero and no stdout expectation", call: scenario.CLICall{Args: []string{"pair"}}},
		{name: "stdout contains", result: client.CLIResult{Stdout: "Pairing code 123"}, call: scenario.CLICall{Args: []string{"pair"}, Stdout: "code 123"}},
		{name: "expected non-zero exit", result: client.CLIResult{Exit: 2}, call: scenario.CLICall{Args: []string{"x"}, Exit: 2}},
		{name: "wrong exit", result: client.CLIResult{Exit: 1, Stderr: "bad"}, call: scenario.CLICall{Args: []string{"x"}}, wantErr: variant.ErrUnexpected},
		{name: "missing stdout", result: client.CLIResult{Stdout: "other"}, call: scenario.CLICall{Args: []string{"x"}, Stdout: "needle"}, wantErr: variant.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.result = tc.result
			job := jobOf(scenario.VariantSteady, []scenario.Step{{CLI: &tc.call}}, []scenario.Check{{Stream: "x"}})
			require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestCLICallRunFailure(t *testing.T) {
	r := newRig()
	r.failOn["cli:pair"] = errBoom
	job := jobOf(scenario.VariantSteady, []scenario.Step{{CLI: &scenario.CLICall{Args: []string{"pair"}}}}, nil)
	require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), errBoom)
}

func TestAPICallExpectations(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		expect  map[string]any
		wantErr error
	}{
		{name: "2xx with no expectation", status: 200, body: `{"data":{}}`},
		{name: "4xx without a status expectation", status: 409, body: `{"data":{}}`, wantErr: variant.ErrUnexpected},
		{name: "4xx expected", status: 409, body: `{"data":{}}`, expect: map[string]any{"status": 409}},
		{name: "status mismatch", status: 200, body: `{"data":{}}`, expect: map[string]any{"status": 404}, wantErr: variant.ErrUnexpected},
		{name: "field equal", status: 200, body: `{"data":{"state":"idle","count":2}}`, expect: map[string]any{"state": "idle", "count": 2}},
		{name: "field differs", status: 200, body: `{"data":{"state":"busy"}}`, expect: map[string]any{"state": "idle"}, wantErr: variant.ErrUnexpected},
		{name: "field missing", status: 200, body: `{"data":{}}`, expect: map[string]any{"state": "idle"}, wantErr: variant.ErrUnexpected},
		{name: "status and field together", status: 201, body: `{"data":{"id":"a"}}`, expect: map[string]any{"status": 201, "id": "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.status, r.body = tc.status, tc.body
			step := scenario.Step{Get: &scenario.Call{Action: "thread.get", Expect: tc.expect}}
			job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})
			err := variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestAPICallRefusesABodyThatIsNotJSON(t *testing.T) {
	r := newRig()
	r.body = "nope"
	step := scenario.Step{Get: &scenario.Call{Action: "thread.get", Expect: map[string]any{"id": "a"}}}
	job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})
	var syntax *json.SyntaxError
	require.ErrorAs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), &syntax)
}
