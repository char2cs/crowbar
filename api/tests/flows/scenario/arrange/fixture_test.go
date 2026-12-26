package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture arrange.Fixture
		wantErr error
	}{
		{name: "space", fixture: arrange.Fixture{Space: "main"}},
		{name: "repo", fixture: arrange.Fixture{Repo: &arrange.RepoFixture{Commits: 2}}},
		{name: "provider", fixture: arrange.Fixture{Provider: "claude.yaml"}},
		{name: "descriptor", fixture: arrange.Fixture{Descriptor: "acme"}},
		{name: "descriptor with a path", fixture: arrange.Fixture{Descriptor: "a/b"}, wantErr: kind.ErrInvalidName},
		{name: "missing cli", fixture: arrange.Fixture{MissingCLI: "claude"}},
		{name: "missing cli with a path", fixture: arrange.Fixture{MissingCLI: "bin/claude"}, wantErr: kind.ErrInvalidName},
		{name: "thread", fixture: arrange.Fixture{Thread: "seed"}},
		{name: "thread with a path", fixture: arrange.Fixture{Thread: "a/b"}, wantErr: kind.ErrInvalidName},
		{name: "extension", fixture: arrange.Fixture{Extension: "sample.crowbar-ext"}},
		{name: "engine", fixture: arrange.Fixture{Engine: &arrange.EngineFixture{Listen: []condition.Listener{"unix"}}}},
		{name: "engine without listeners", fixture: arrange.Fixture{Engine: &arrange.EngineFixture{}}, wantErr: arrange.ErrNoListener},
		{name: "hosts", fixture: arrange.Fixture{Hosts: []arrange.HostFixture{{Name: "far", TLS: true}}}},
		{name: "empty hosts", fixture: arrange.Fixture{Hosts: []arrange.HostFixture{}}, wantErr: arrange.ErrNoHosts},
		{name: "empty", fixture: arrange.Fixture{}, wantErr: kind.ErrMemberCount},
		{name: "two kinds", fixture: arrange.Fixture{Space: "main", Provider: "x"}, wantErr: kind.ErrMemberCount},
		{name: "invalid repo", fixture: arrange.Fixture{Repo: &arrange.RepoFixture{Commits: -1}}, wantErr: arrange.ErrNegativeCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
