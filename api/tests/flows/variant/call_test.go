package variant_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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
		{name: "stderr contains", result: client.CLIResult{Stderr: "needs approval"}, call: scenario.CLICall{Args: []string{"x"}, Stderr: "approval"}},
		{name: "missing stderr", result: client.CLIResult{Stderr: "other"}, call: scenario.CLICall{Args: []string{"x"}, Stderr: "approval"}, wantErr: variant.ErrUnexpected},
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

func playSteps(
	r *rig,
	steps []scenario.Step,
	then ...scenario.Check,
) error {
	if then == nil {
		then = []scenario.Check{{Stream: "x"}}
	}
	return variant.NewPlayer(engine.V1, r).Execute(context.Background(), jobOf(scenario.VariantSteady, steps, then))
}

func TestCapturedValuesFlowIntoLaterStepsAndChecks(t *testing.T) {
	r := newRig()
	r.body = `{"data":{"id":"abc","items":[{"ref":"r0"}]}}`
	steps := []scenario.Step{
		{Get: &scenario.Call{Action: "first"}, Capture: map[string]string{"made": "/id", "ref": "/items/0/ref"}},
		{Post: &scenario.Call{Action: "second", Args: map[string]any{"id": "${made}", "note": "ref-${ref}", "nested": []any{"${made}"}}}},
	}
	then := scenario.Check{Get: &scenario.Call{Action: "third", Expect: map[string]any{"id": "${made}"}}}
	require.NoError(t, playSteps(r, steps, then))
	require.Equal(t, map[string]any{"id": "abc", "note": "ref-r0", "nested": []any{"abc"}}, r.args["second"])
}

func TestAnUnresolvedReferenceFailsTheStep(t *testing.T) {
	r := newRig()
	steps := []scenario.Step{{Post: &scenario.Call{Action: "second", Args: map[string]any{"id": "${made}"}}}}
	require.ErrorIs(t, playSteps(r, steps), variant.ErrUnresolved)
	require.NotContains(t, r.ops(), "do:/second")
}

func TestACaptureThatFindsNothingFailsTheStep(t *testing.T) {
	r := newRig()
	steps := []scenario.Step{{Get: &scenario.Call{Action: "first"}, Capture: map[string]string{"made": "/id"}}}
	require.ErrorIs(t, playSteps(r, steps), variant.ErrNoPointerTarget)
}

func TestCLIStdoutIsCapturedAndStdinIsFed(t *testing.T) {
	testdata := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(testdata, "in.jsonl"), []byte("line one\n"), 0o600))
	tests := []struct {
		name      string
		stdin     string
		wantStdin string
	}{
		{name: "inline text", stdin: "hello ${made}", wantStdin: "hello abc"},
		{name: "a fixture file", stdin: "${fixture.in.jsonl}", wantStdin: "line one\n"},
		{name: "no stdin"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.testdata = testdata
			r.result = client.CLIResult{Stdout: `{"id":"abc"}`}
			steps := []scenario.Step{
				{CLI: &scenario.CLICall{Args: []string{"made"}, Stdout: "abc"}, Capture: map[string]string{"made": "/id"}},
				{CLI: &scenario.CLICall{Args: []string{"mcp", "${made}"}, Stdin: tc.stdin, Stdout: "abc"}},
			}
			require.NoError(t, playSteps(r, steps))
			require.Contains(t, r.ops(), "cli:mcp abc")
			require.Equal(t, tc.wantStdin, r.stdin)
		})
	}
}

func TestAStdinFixtureThatIsMissingFailsTheStep(t *testing.T) {
	r := newRig()
	r.testdata = t.TempDir()
	steps := []scenario.Step{{CLI: &scenario.CLICall{Args: []string{"mcp"}, Stdin: "${fixture.absent}"}}}
	require.ErrorIs(t, playSteps(r, steps), os.ErrNotExist)
}

func TestAStepTargetsTheHostItNames(t *testing.T) {
	r := newRig()
	far := newRig()
	far.result = client.CLIResult{Stdout: "far"}
	r.hosts = map[string]variant.Host{"far": {Link: far, Commands: far}}
	steps := []scenario.Step{
		{Host: "far", Post: &scenario.Call{Action: "remote"}},
		{Host: "far", CLI: &scenario.CLICall{Args: []string{"status"}, Stdout: "far"}},
		{Post: &scenario.Call{Action: "local"}},
	}
	require.NoError(t, playSteps(r, steps))
	require.Equal(t, []string{"do:/remote", "cli:status"}, far.ops())
	require.NotContains(t, r.ops(), "do:/remote")
	require.Contains(t, r.ops(), "do:/local")
}

func TestAStepNamingAnUnknownHostFails(t *testing.T) {
	steps := []scenario.Step{{Host: "ghost", Post: &scenario.Call{Action: "remote"}}}
	require.ErrorIs(t, playSteps(newRig(), steps), variant.ErrUnknownHost)
	steps = []scenario.Step{{Host: "ghost", CLI: &scenario.CLICall{Args: []string{"x"}}}}
	require.ErrorIs(t, playSteps(newRig(), steps), variant.ErrUnknownHost)
}

func TestAnEngineErrorFaultIsHandedToTheInjector(t *testing.T) {
	r := newRig()
	steps := []scenario.Step{{Fault: &scenario.Fault{Kind: scenario.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 1}}}
	require.NoError(t, playSteps(r, steps))
	require.Contains(t, r.ops(), "inject:engine-error:")
}
