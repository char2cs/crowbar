package request_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	domaincli "github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func TestCLICallExpectations(t *testing.T) {
	tests := []struct {
		name    string
		result  domaincli.CLIResult
		call    invoke.CLICall
		wantErr error
	}{
		{name: "exit zero and no stdout expectation", call: invoke.CLICall{Args: []string{"pair"}}},
		{name: "stdout contains", result: domaincli.CLIResult{Stdout: "Pairing code 123"}, call: invoke.CLICall{Args: []string{"pair"}, Stdout: "code 123"}},
		{name: "expected non-zero exit", result: domaincli.CLIResult{Exit: 2}, call: invoke.CLICall{Args: []string{"x"}, Exit: 2}},
		{name: "wrong exit", result: domaincli.CLIResult{Exit: 1, Stderr: "bad"}, call: invoke.CLICall{Args: []string{"x"}}, wantErr: ledger.ErrUnexpected},
		{name: "stderr contains", result: domaincli.CLIResult{Stderr: "needs approval"}, call: invoke.CLICall{Args: []string{"x"}, Stderr: "approval"}},
		{name: "missing stderr", result: domaincli.CLIResult{Stderr: "other"}, call: invoke.CLICall{Args: []string{"x"}, Stderr: "approval"}, wantErr: ledger.ErrUnexpected},
		{name: "missing stdout", result: domaincli.CLIResult{Stdout: "other"}, call: invoke.CLICall{Args: []string{"x"}, Stdout: "needle"}, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Result = tc.result
			job := playbook.Job(condition.VariantSteady, []script.Step{{CLI: &tc.call}}, []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestCLICallRunFailure(t *testing.T) {
	r := fakerig.New()
	r.FailOn["cli:pair"] = boom.Err
	job := playbook.Job(condition.VariantSteady, []script.Step{{CLI: &invoke.CLICall{Args: []string{"pair"}}}}, nil)
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), boom.Err)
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
		{name: "4xx without a status expectation", status: 409, body: `{"data":{}}`, wantErr: ledger.ErrUnexpected},
		{name: "4xx expected", status: 409, body: `{"data":{}}`, expect: map[string]any{"status": 409}},
		{name: "status mismatch", status: 200, body: `{"data":{}}`, expect: map[string]any{"status": 404}, wantErr: ledger.ErrUnexpected},
		{name: "field equal", status: 200, body: `{"data":{"state":"idle","count":2}}`, expect: map[string]any{"state": "idle", "count": 2}},
		{name: "field differs", status: 200, body: `{"data":{"state":"busy"}}`, expect: map[string]any{"state": "idle"}, wantErr: ledger.ErrUnexpected},
		{name: "field missing", status: 200, body: `{"data":{}}`, expect: map[string]any{"state": "idle"}, wantErr: ledger.ErrUnexpected},
		{name: "status and field together", status: 201, body: `{"data":{"id":"a"}}`, expect: map[string]any{"status": 201, "id": "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Status, r.Body = tc.status, tc.body
			step := script.Step{Get: &invoke.Call{Action: "thread.get", Expect: tc.expect}}
			job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})
			err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestAPICallRefusesABodyThatIsNotJSON(t *testing.T) {
	r := fakerig.New()
	r.Body = "nope"
	step := script.Step{Get: &invoke.Call{Action: "thread.get", Expect: map[string]any{"id": "a"}}}
	job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})
	var syntax *json.SyntaxError
	require.ErrorAs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), &syntax)
}

func TestCapturedValuesFlowIntoLaterStepsAndChecks(t *testing.T) {
	r := fakerig.New()
	r.Body = `{"data":{"id":"abc","items":[{"ref":"r0"}]}}`
	steps := []script.Step{
		{Get: &invoke.Call{Action: "first"}, Capture: map[string]string{"made": "/id", "ref": "/items/0/ref"}},
		{Post: &invoke.Call{Action: "second", Args: map[string]any{"id": "${made}", "note": "ref-${ref}", "nested": []any{"${made}"}}}},
	}
	then := script.Check{Get: &invoke.Call{Action: "third", Expect: map[string]any{"id": "${made}"}}}
	require.NoError(t, fakerig.PlaySteps(r, steps, then))
	require.Equal(t, map[string]any{"id": "abc", "note": "ref-r0", "nested": []any{"abc"}}, r.Args["second"])
}

func TestAnUnresolvedReferenceFailsTheStep(t *testing.T) {
	r := fakerig.New()
	steps := []script.Step{{Post: &invoke.Call{Action: "second", Args: map[string]any{"id": "${made}"}}}}
	require.ErrorIs(t, fakerig.PlaySteps(r, steps), ledger.ErrUnresolved)
	require.NotContains(t, r.Ops(), "do:/second")
}

func TestACaptureThatFindsNothingFailsTheStep(t *testing.T) {
	r := fakerig.New()
	steps := []script.Step{{Get: &invoke.Call{Action: "first"}, Capture: map[string]string{"made": "/id"}}}
	require.ErrorIs(t, fakerig.PlaySteps(r, steps), ledger.ErrNoPointerTarget)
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
			r := fakerig.New()
			r.Testdata = testdata
			r.Result = domaincli.CLIResult{Stdout: `{"id":"abc"}`}
			steps := []script.Step{
				{CLI: &invoke.CLICall{Args: []string{"made"}, Stdout: "abc"}, Capture: map[string]string{"made": "/id"}},
				{CLI: &invoke.CLICall{Args: []string{"mcp", "${made}"}, Stdin: tc.stdin, Stdout: "abc"}},
			}
			require.NoError(t, fakerig.PlaySteps(r, steps))
			require.Contains(t, r.Ops(), "cli:mcp abc")
			require.Equal(t, tc.wantStdin, r.Stdin)
		})
	}
}

func TestAStdinFixtureThatIsMissingFailsTheStep(t *testing.T) {
	r := fakerig.New()
	r.Testdata = t.TempDir()
	steps := []script.Step{{CLI: &invoke.CLICall{Args: []string{"mcp"}, Stdin: "${fixture.absent}"}}}
	require.ErrorIs(t, fakerig.PlaySteps(r, steps), os.ErrNotExist)
}

func TestAStepTargetsTheHostItNames(t *testing.T) {
	r := fakerig.New()
	far := fakerig.New()
	far.Result = domaincli.CLIResult{Stdout: "far"}
	r.Hosts = map[string]endpoint.Host{"far": {Link: far, Commands: far}}
	steps := []script.Step{
		{Host: "far", Post: &invoke.Call{Action: "remote"}},
		{Host: "far", CLI: &invoke.CLICall{Args: []string{"status"}, Stdout: "far"}},
		{Post: &invoke.Call{Action: "local"}},
	}
	require.NoError(t, fakerig.PlaySteps(r, steps))
	require.Equal(t, []string{"do:/remote", "cli:status"}, far.Ops())
	require.NotContains(t, r.Ops(), "do:/remote")
	require.Contains(t, r.Ops(), "do:/local")
}

func TestAStepNamingAnUnknownHostFails(t *testing.T) {
	steps := []script.Step{{Host: "ghost", Post: &invoke.Call{Action: "remote"}}}
	require.ErrorIs(t, fakerig.PlaySteps(fakerig.New(), steps), stage.ErrUnknownHost)
	steps = []script.Step{{Host: "ghost", CLI: &invoke.CLICall{Args: []string{"x"}}}}
	require.ErrorIs(t, fakerig.PlaySteps(fakerig.New(), steps), stage.ErrUnknownHost)
}

func TestAnEngineErrorFaultIsHandedToTheInjector(t *testing.T) {
	r := fakerig.New()
	steps := []script.Step{{Fault: &condition.Fault{Kind: condition.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 1}}}
	require.NoError(t, fakerig.PlaySteps(r, steps))
	require.Contains(t, r.Ops(), "inject:engine-error:")
}
