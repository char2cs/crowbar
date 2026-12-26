package scenario_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type anyFailure struct{}

func (anyFailure) Error() string {
	return "any failure"
}

func requireOutcome(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	var marker anyFailure
	if errors.As(want, &marker) {
		require.Error(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}

func replaceIn(
	t *testing.T,
	old string,
	replacement string,
) string {
	t.Helper()
	return strings.Replace(validScenario(t), old, replacement, 1)
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "full scenario", source: validScenario(t)},
		{name: "unknown surface", source: replaceIn(t, "surfaces: [api, cli, shell, pane]", "surfaces: [api, mobile]"), wantErr: kind.ErrUnknownSurface},
		{name: "no surfaces", source: replaceIn(t, "surfaces: [api, cli, shell, pane]", "surfaces: []"), wantErr: scenario.ErrEmptySection},
		{name: "unknown variant", source: replaceIn(t, "provider-hang", "chaos"), wantErr: condition.ErrUnknownVariant},
		{name: "shell restart without shell", source: replaceIn(t, "surfaces: [api, cli, shell, pane]", "surfaces: [api, cli, pane]"), wantErr: kind.ErrSurfaceNotDeclared},
		{name: "bad id", source: replaceIn(t, "UF-THR-03", "THR-3"), wantErr: kind.ErrInvalidID},
		{name: "two members in one step", source: replaceIn(t, "  - key: mod+n\n", "  - key: mod+n\n    type: x\n"), wantErr: kind.ErrMemberCount},
		{name: "no steps", source: "id: UF-THR-03\nsurfaces: [api]\nwhen: []\nthen: []\n", wantErr: scenario.ErrEmptySection},
		{name: "unreadable yaml", source: "id: [", wantErr: anyFailure{}},
		{name: "empty document", source: "", wantErr: anyFailure{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Parse([]byte(tc.source))
			requireOutcome(t, err, tc.wantErr)
		})
	}
}

func TestParseKeepsEveryStep(t *testing.T) {
	parsed, err := scenario.Parse([]byte(validScenario(t)))
	require.NoError(t, err)
	require.Equal(t, kind.ID("UF-THR-03"), parsed.ID)
	require.Len(t, parsed.Given, 3)
	require.Len(t, parsed.When, 10)
	require.Len(t, parsed.Then, 5)
	require.Equal(t, 30*time.Second, parsed.When[5].WaitFor.Deadline)
	require.Equal(t, 5*time.Second, *parsed.When[6].ClockAdvance)
	require.Equal(t, "tool.started", parsed.When[7].Fault.On)
}

func TestLoad(t *testing.T) {
	files := fstest.MapFS{
		"scenarios/THR/UF-THR-03.yaml": {Data: []byte(validScenario(t))},
		"scenarios/GIT/UF-THR-03.yaml": {Data: []byte(validScenario(t))},
		"scenarios/THR/UF-THR-04.yaml": {Data: []byte(validScenario(t))},
		"scenarios/THR/UF-THR-05.yaml": {Data: []byte("id: [")},
		"scenarios/THR/UF-THR-06.yaml": {Data: []byte("")},
	}
	tests := []struct {
		name    string
		file    string
		wantErr error
	}{
		{name: "matching path", file: "scenarios/THR/UF-THR-03.yaml"},
		{name: "wrong area folder", file: "scenarios/GIT/UF-THR-03.yaml", wantErr: scenario.ErrPathMismatch},
		{name: "wrong file name", file: "scenarios/THR/UF-THR-04.yaml", wantErr: scenario.ErrPathMismatch},
		{name: "unreadable yaml", file: "scenarios/THR/UF-THR-05.yaml", wantErr: anyFailure{}},
		{name: "empty file", file: "scenarios/THR/UF-THR-06.yaml", wantErr: anyFailure{}},
		{name: "missing file", file: "scenarios/THR/UF-THR-99.yaml", wantErr: anyFailure{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Load(files, tc.file)
			requireOutcome(t, err, tc.wantErr)
		})
	}
}

const dslScenario = `id: UF-THR-03
surfaces: [api]
when:
  - get: {action: thread.create}
    capture: {thread: /id, ask: "/rows[kind=ask]/seq"}
  - wait-for:
      event: row
      scope: "chat:${thread}"
      deadline: 30s
      match: {"/scope/id": "${thread}", "/rows[kind=ask]/kind": ask}
  - get-until:
      action: thread.get
      args: {id: "${thread}"}
      deadline: 20s
      expect: {working: false}
    capture: {state: /state}
  - post:
      action: thread.delete
      args: {id: "${thread}"}
      headers: {Crowbar-Discard-Work: "yes"}
then:
  - get:
      action: thread.row.list
      contains: {rows: [{kind: ask}]}
      expect: {"/rows[kind=ask]/seq": "${ask}"}
`

func TestParseDocumentsTheExpectationDSL(t *testing.T) {
	parsed, err := scenario.Parse([]byte(dslScenario))
	require.NoError(t, err)
	require.Equal(t, "/rows[kind=ask]/seq", parsed.When[0].Capture["ask"])
	require.Equal(t, "ask", parsed.When[1].WaitFor.Match["/rows[kind=ask]/kind"])
	require.Equal(t, "chat:${thread}", parsed.When[1].WaitFor.Scope)
	require.Equal(t, 20*time.Second, parsed.When[2].GetUntil.Deadline)
	require.Equal(t, "thread.get", parsed.When[2].GetUntil.Action)
	require.Equal(t, "/state", parsed.When[2].Capture["state"])
	require.Equal(t, "yes", parsed.When[3].Post.Headers["Crowbar-Discard-Work"])
	require.Contains(t, parsed.Then[0].Get.Contains, "rows")
	require.Contains(t, parsed.Then[0].Get.Expect, "/rows[kind=ask]/seq")
}

func TestParseRejectsAMatchWithoutAPointer(t *testing.T) {
	source := strings.Replace(dslScenario, `"/scope/id": "${thread}"`, `scope: x`, 1)
	_, err := scenario.Parse([]byte(source))
	require.ErrorIs(t, err, kind.ErrBadPointer)
}

const overrideScenario = `id: UF-THR-03
surfaces: [api]
variants: [steady, engine-kill9-prompt]
when:
  - id: prompt
    post: {action: thread.send, expect: {status: 409, variants: {engine-kill9-prompt: {status: 200}}}}
then:
  - get: {action: thread.get, expect: {state: idle, variants: {steady: {state: busy}}}}
`

func TestScenarioExpectOverrides(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(string) string
		wantErr error
	}{
		{name: "listed variants", mutate: func(s string) string { return s }},
		{name: "unlisted variant", mutate: func(s string) string { return strings.Replace(s, "variants: {steady", "variants: {provider-hang", 1) }, wantErr: invoke.ErrUnlistedVariant},
		{name: "override not a mapping", mutate: func(s string) string {
			return strings.Replace(s, "engine-kill9-prompt: {status: 200}", "engine-kill9-prompt: 200", 1)
		}, wantErr: invoke.ErrBadOverride},
		{name: "variants not a mapping", mutate: func(s string) string {
			return strings.Replace(s, "variants: {engine-kill9-prompt: {status: 200}}", "variants: 3", 1)
		}, wantErr: invoke.ErrBadOverride},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Parse([]byte(tc.mutate(overrideScenario)))
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestScenarioForVariantResolvesStepsAndChecks(t *testing.T) {
	parsed, err := scenario.Parse([]byte(overrideScenario))
	require.NoError(t, err)
	resolved := parsed.ForVariant("engine-kill9-prompt", daemon.V1)
	require.Equal(t, map[string]any{"status": 200}, resolved.When[0].Post.Expect)
	require.Equal(t, map[string]any{"state": "idle"}, resolved.Then[0].Get.Expect)
	require.Contains(t, parsed.When[0].Post.Expect, "variants")
}

func TestScenarioForVariantRunsAVariantOnlyStepThereAlone(t *testing.T) {
	restricted := overrideScenario[:strings.Index(overrideScenario, "then:")] +
		"  - id: again\n    only-in: [engine-kill9-prompt]\n    post: {action: thread.send}\n" +
		overrideScenario[strings.Index(overrideScenario, "then:"):]
	parsed, err := scenario.Parse([]byte(restricted))
	require.NoError(t, err)

	require.Len(t, parsed.ForVariant("engine-kill9-prompt", daemon.V1).When, 2)
	require.Len(t, parsed.ForVariant("steady", daemon.V1).When, 1)
	_, err = scenario.Parse([]byte(strings.Replace(restricted, "only-in: [engine-kill9-prompt]", "only-in: [provider-hang]", 1)))
	require.ErrorIs(t, err, invoke.ErrUnlistedVariant)
}

func validScenario(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("testdata/valid.yaml")
	require.NoError(t, err)
	return string(data)
}

func TestScenarioForVariantMakesAVariantOnlyCheckThereAlone(t *testing.T) {
	restricted := overrideScenario + "  - only-in: [engine-kill9-prompt]\n    stream: late\n"
	parsed, err := scenario.Parse([]byte(restricted))
	require.NoError(t, err)

	require.Len(t, parsed.ForVariant("engine-kill9-prompt", daemon.V1).Then, 2)
	require.Len(t, parsed.ForVariant("steady", daemon.V1).Then, 1)
	_, err = scenario.Parse([]byte(strings.Replace(restricted, "only-in: [engine-kill9-prompt]", "only-in: [provider-hang]", 1)))
	require.ErrorIs(t, err, invoke.ErrUnlistedVariant)
}
