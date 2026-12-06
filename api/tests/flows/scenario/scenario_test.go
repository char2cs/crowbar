package scenario_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const validScenario = `id: UF-THR-03
surfaces: [api, cli, shell, pane]
variants: [steady, engine-kill9-mid-turn, provider-hang, shell-restart]
given:
  - space: main
  - repo: {commits: 2, origin: true}
  - provider: scripts/claude.yaml
when:
  - key: mod+n
  - type: hello
  - post: {action: thread.send, args: {text: hi}}
  - get: {action: thread.get}
  - cli: {args: [ext, install, pkg.crowbar-ext]}
  - wait-for: {event: turn.finished, deadline: 30s}
  - clock.advance: 5s
  - fault: {kind: kill9, on: tool.started}
  - pane.query: {label: Chat}
  - pane.eval: {label: Chat, script: "1"}
then:
  - stream: turn.finished
  - file: {path: README.md, contains: hello}
  - get: {action: thread.get, expect: {state: idle}}
  - cli: {args: [pair], exit: 0}
  - pane.query: {label: Chat, expect: done}
`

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
	old string,
	replacement string,
) string {
	return strings.Replace(validScenario, old, replacement, 1)
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "full scenario", source: validScenario},
		{name: "unknown surface", source: replaceIn("surfaces: [api, cli, shell, pane]", "surfaces: [api, mobile]"), wantErr: scenario.ErrUnknownSurface},
		{name: "no surfaces", source: replaceIn("surfaces: [api, cli, shell, pane]", "surfaces: []"), wantErr: scenario.ErrEmptySection},
		{name: "unknown variant", source: replaceIn("provider-hang", "chaos"), wantErr: scenario.ErrUnknownVariant},
		{name: "shell restart without shell", source: replaceIn("surfaces: [api, cli, shell, pane]", "surfaces: [api, cli, pane]"), wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "bad id", source: replaceIn("UF-THR-03", "THR-3"), wantErr: scenario.ErrInvalidID},
		{name: "two members in one step", source: replaceIn("  - key: mod+n\n", "  - key: mod+n\n    type: x\n"), wantErr: scenario.ErrMemberCount},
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
	parsed, err := scenario.Parse([]byte(validScenario))
	require.NoError(t, err)
	require.Equal(t, scenario.ID("UF-THR-03"), parsed.ID)
	require.Len(t, parsed.Given, 3)
	require.Len(t, parsed.When, 10)
	require.Len(t, parsed.Then, 5)
	require.Equal(t, 30*time.Second, parsed.When[5].WaitFor.Deadline)
	require.Equal(t, 5*time.Second, *parsed.When[6].ClockAdvance)
	require.Equal(t, "tool.started", parsed.When[7].Fault.On)
}

func TestLoad(t *testing.T) {
	files := fstest.MapFS{
		"scenarios/THR/UF-THR-03.yaml": {Data: []byte(validScenario)},
		"scenarios/GIT/UF-THR-03.yaml": {Data: []byte(validScenario)},
		"scenarios/THR/UF-THR-04.yaml": {Data: []byte(validScenario)},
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
