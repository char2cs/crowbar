package soak_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func TestPrepareSeedsBothSpacesAndFindsTheGitFolder(t *testing.T) {
	fixture := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(fixture, "README.md"), []byte("x"), 0o600))
	caller := &double.ScriptedCaller{Answers: map[string]string{
		"space.create":     `{"id":"space-9"}`,
		"home.folder.list": `{"folders":[{"id":"core","owner":"core"},{"id":"git-1","owner":"git"}]}`,
	}}
	config := soak.Config{Workdir: t.TempDir(), Fixture: fixture}

	targets, err := soak.Prepare(t.Context(), config, double.FlowOver(caller))

	require.NoError(t, err)
	assert.Equal(t, harness.Targets{Space: "space-9", RepoSpace: "space-9", GitFolder: "git-1"}, targets)
	assert.Equal(t, []string{"space.create", "space.create", "git.action", "home.folder.list"}, caller.Seen())
}

func TestPrepareFailsWhenTheFixtureIsMissing(t *testing.T) {
	config := soak.Config{Workdir: t.TempDir(), Fixture: filepath.Join(t.TempDir(), "absent")}

	_, err := soak.Prepare(t.Context(), config, double.FlowOver(&double.ScriptedCaller{}))

	require.Error(t, err)
}

func TestPrepareFailsWhenASpaceCannotBeCreated(t *testing.T) {
	config := soak.Config{Workdir: t.TempDir(), Fixture: t.TempDir()}

	_, err := soak.Prepare(t.Context(), config, double.FlowOver(&double.ScriptedCaller{Failing: "space.create"}))

	require.ErrorIs(t, err, double.ErrScripted)
}
