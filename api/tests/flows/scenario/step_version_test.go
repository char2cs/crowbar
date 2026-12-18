package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const versionScenario = `id: UF-THR-03
surfaces: [api]
variants: [steady]
when:
  - id: create
    post: {action: thread.create, expect: {status: 200}}
    capture: {thread: /data/id}
    versions:
      v0: {expect: {status: 201}, capture: {thread: /id}}
  - id: finish
    wait-for: {event: turn.finished, deadline: 5s}
    versions:
      v1: {wait-for: {event: turn.completed, deadline: 9s}}
then:
  - get: {action: thread.get, args: {id: "${thread}"}}
`

func TestScenarioVersionOverrides(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(string) string
		wantErr error
	}{
		{name: "both versions", mutate: func(s string) string { return s }},
		{name: "unknown version", mutate: func(s string) string { return replaceOnce(s, "      v0:", "      v2:") }, wantErr: scenario.ErrUnknownAPIVersion},
		{name: "empty override", mutate: func(s string) string {
			return replaceOnce(s, "v0: {expect: {status: 201}, capture: {thread: /id}}", "v0: {}")
		}, wantErr: scenario.ErrEmptyVersion},
		{name: "wait-for override on a step without one", mutate: func(s string) string {
			return replaceOnce(s, "v0: {expect: {status: 201}", "v0: {wait-for: {event: x, deadline: 1s}, expect: {status: 201}")
		}, wantErr: scenario.ErrVersionTarget},
		{name: "invalid override", mutate: func(s string) string { return replaceOnce(s, "capture: {thread: /id}", "capture: {thread: id}") }, wantErr: scenario.ErrBadPointer},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Parse([]byte(tc.mutate(versionScenario)))
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestScenarioVersionOverrideRefusesUnknownKeys(t *testing.T) {
	_, err := scenario.Parse([]byte(replaceOnce(versionScenario, "v0: {expect", "v0: {surface: api, expect")))
	require.ErrorContains(t, err, "surface")
}

func TestScenarioForVariantAppliesTheVersion(t *testing.T) {
	parsed, err := scenario.Parse([]byte(versionScenario))
	require.NoError(t, err)
	tests := []struct {
		name        string
		version     daemon.APIVersion
		wantStatus  int
		wantPointer string
		wantEvent   string
	}{
		{name: "v0", version: daemon.V0, wantStatus: 201, wantPointer: "/id", wantEvent: "turn.finished"},
		{name: "v1", version: daemon.V1, wantStatus: 200, wantPointer: "/data/id", wantEvent: "turn.completed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resolved := parsed.ForVariant(scenario.VariantSteady, tc.version)
			require.Equal(t, tc.wantStatus, resolved.When[0].Post.Expect["status"])
			require.Equal(t, tc.wantPointer, resolved.When[0].Capture["thread"])
			require.Equal(t, tc.wantEvent, resolved.When[1].WaitFor.Event)
		})
	}
	require.Equal(t, 200, parsed.When[0].Post.Expect["status"])
}
