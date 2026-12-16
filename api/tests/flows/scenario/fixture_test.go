package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture scenario.Fixture
		wantErr error
	}{
		{name: "space", fixture: scenario.Fixture{Space: "main"}},
		{name: "repo", fixture: scenario.Fixture{Repo: &scenario.RepoFixture{Commits: 2}}},
		{name: "provider", fixture: scenario.Fixture{Provider: "claude.yaml"}},
		{name: "descriptor", fixture: scenario.Fixture{Descriptor: "acme"}},
		{name: "descriptor with a path", fixture: scenario.Fixture{Descriptor: "a/b"}, wantErr: scenario.ErrInvalidName},
		{name: "missing cli", fixture: scenario.Fixture{MissingCLI: "claude"}},
		{name: "missing cli with a path", fixture: scenario.Fixture{MissingCLI: "bin/claude"}, wantErr: scenario.ErrInvalidName},
		{name: "thread", fixture: scenario.Fixture{Thread: "seed"}},
		{name: "thread with a path", fixture: scenario.Fixture{Thread: "a/b"}, wantErr: scenario.ErrInvalidName},
		{name: "extension", fixture: scenario.Fixture{Extension: "sample.crowbar-ext"}},
		{name: "engine", fixture: scenario.Fixture{Engine: &scenario.EngineFixture{Listen: []scenario.Listener{"unix"}}}},
		{name: "engine without listeners", fixture: scenario.Fixture{Engine: &scenario.EngineFixture{}}, wantErr: scenario.ErrNoListener},
		{name: "hosts", fixture: scenario.Fixture{Hosts: []scenario.HostFixture{{Name: "far", TLS: true}}}},
		{name: "empty hosts", fixture: scenario.Fixture{Hosts: []scenario.HostFixture{}}, wantErr: scenario.ErrNoHosts},
		{name: "empty", fixture: scenario.Fixture{}, wantErr: scenario.ErrMemberCount},
		{name: "two kinds", fixture: scenario.Fixture{Space: "main", Provider: "x"}, wantErr: scenario.ErrMemberCount},
		{name: "invalid repo", fixture: scenario.Fixture{Repo: &scenario.RepoFixture{Commits: -1}}, wantErr: scenario.ErrNegativeCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
