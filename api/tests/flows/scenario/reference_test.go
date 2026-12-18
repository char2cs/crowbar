package scenario_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func TestReferences(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "none", text: "plain"},
		{name: "one", text: "id ${a}", want: []string{"a"}},
		{name: "several", text: "${a}/${b.c}", want: []string{"a", "b.c"}},
		{name: "unclosed", text: "${a", want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, scenario.References(tc.text))
		})
	}
	require.Equal(t, "${x}", scenario.Reference("x"))
}

type fixtureReferenceCase struct {
	name         string
	reference    string
	wantRelative string
	want         bool
}

func checkFixtureReference(
	t *testing.T,
	tc fixtureReferenceCase,
) {
	t.Helper()
	relative, found := scenario.IsFixtureReference(tc.reference)
	require.Equal(t, tc.want, found)
	if tc.want {
		require.Equal(t, tc.wantRelative, relative)
	}
}

func TestIsFixtureReference(t *testing.T) {
	tests := []fixtureReferenceCase{
		{name: "a file", reference: "fixture.mcp/hello.json", wantRelative: "mcp/hello.json", want: true},
		{name: "nothing after the prefix", reference: "fixture."},
		{name: "escaping upward", reference: "fixture../x"},
		{name: "another name", reference: "workdir"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkFixtureReference(t, tc)
		})
	}
}

const refHead = `id: UF-ONB-01
surfaces: [api, cli]
`

const refGiven = `given:
  - space: main
  - repo: {name: lib, commits: 1}
  - hosts: [{name: h1, tls: true}]
`

type referenceCase struct {
	name    string
	source  string
	wantErr error
}

func checkReference(
	t *testing.T,
	tc referenceCase,
) {
	t.Helper()
	_, err := scenario.Parse([]byte(tc.source))
	require.ErrorIs(t, err, tc.wantErr)
	if errors.Is(tc.wantErr, scenario.ErrUnknownReference) {
		require.ErrorContains(t, err, "space.<name>.path")
	}
}

func TestParseChecksReferences(t *testing.T) {
	tests := []referenceCase{
		{name: "fixture names", source: refHead + refGiven + `when:
  - get:
      action: a
      args:
        path: ${space.main.path}
        repo: ${repo.lib.path}
        dir: ${workdir}
        url: ${host.h1.url}
        code: ${host.h1.code}
        file: ${fixture.x/y.json}
then:
  - get:
      action: b
      args:
        id: ${space.main.id}
`},
		{name: "a capture from an earlier step", source: refHead + `when:
  - post: {action: a}
    capture: {made: /id}
  - get:
      action: b
      args: {id: "${made}"}
then:
  - get:
      action: c
      args: {id: "${made}"}
`},
		{name: "a capture used by its own step", source: refHead + `when:
  - post:
      action: a
      args: {id: "${made}"}
    capture: {made: /id}
then:
  - get: {action: c}
`, wantErr: scenario.ErrUnknownReference},
		{name: "a capture used before its step", source: refHead + `when:
  - get:
      action: b
      args: {id: "${made}"}
  - post: {action: a}
    capture: {made: /id}
then:
  - get: {action: c}
`, wantErr: scenario.ErrUnknownReference},
		{name: "an unknown name in when", source: refHead + `when:
  - get:
      action: b
      args: {id: "${nope}"}
then:
  - get: {action: c}
`, wantErr: scenario.ErrUnknownReference},
		{name: "an unknown name in then", source: refHead + `when:
  - get: {action: b}
then:
  - get:
      action: c
      expect: {id: "${nope}"}
`, wantErr: scenario.ErrUnknownReference},
		{name: "an undeclared space", source: refHead + `when:
  - get:
      action: b
      args: {p: "${space.main.path}"}
then:
  - get: {action: c}
`, wantErr: scenario.ErrUnknownReference},
		{name: "cli args and stdin", source: refHead + refGiven + `when:
  - cli:
      args: [mcp, "${space.main.path}"]
      stdin: "${fixture.mcp/in.jsonl}"
then:
  - get: {action: c}
`},
		{name: "a bad capture pointer", source: refHead + `when:
  - post: {action: a}
    capture: {made: id}
then:
  - get: {action: c}
`, wantErr: kind.ErrBadPointer},
		{name: "the reserved capture name", source: refHead + `when:
  - post: {action: a}
    capture: {workdir: /id}
then:
  - get: {action: c}
`, wantErr: script.ErrReservedCapture},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkReference(t, tc)
		})
	}
}
