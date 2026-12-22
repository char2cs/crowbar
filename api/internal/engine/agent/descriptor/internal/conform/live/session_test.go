package live

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

var errFactoryDown = errors.New("factory down")

type stubFactory struct {
	err error
}

func (f stubFactory) Runtime(
	_ context.Context,
	_ *spec.Descriptor,
) (
	providerport.Runtime,
	error,
) {
	return providerport.Runtime{Spawner: failingPlanner{}}, f.err
}

type failingPlanner struct{}

func (failingPlanner) SpawnPlan(
	_ template.Values,
	_ []string,
	_ []inject.Step,
) (
	*spawn.Plan,
	error,
) {
	return nil, errFactoryDown
}

func TestNew_PreparesAScratchTreeThatCloseRemoves(t *testing.T) {
	descriptor := &spec.Descriptor{ID: "demo"}

	session, err := New(t.Context(), stubFactory{}, descriptor, Options{})

	require.NoError(t, err)
	assert.DirExists(t, session.home)
	assert.DirExists(t, session.cwd)
	assert.Contains(t, session.cwd, session.scratch)
	assert.NotEmpty(t, session.hooks.url)
	session.Close(t.Context())
	assert.NoDirExists(t, session.scratch)
}

func TestNew_AGivenWorkingDirectoryIsUsedAsIs(t *testing.T) {
	cwd := t.TempDir()

	session, err := New(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, Options{Cwd: cwd})
	require.NoError(t, err)
	t.Cleanup(func() { session.Close(t.Context()) })

	assert.Equal(t, cwd, session.cwd)
	assert.NoDirExists(t, filepath.Join(session.scratch, workDirName))
}

func TestNew_AFactoryFailureLeavesNothingBehind(t *testing.T) {
	scratchRoot := t.TempDir()
	t.Setenv("TMPDIR", scratchRoot)

	_, err := New(t.Context(), stubFactory{err: errFactoryDown}, &spec.Descriptor{ID: "demo"}, Options{})

	require.ErrorIs(t, err, errFactoryDown)
	assert.Contains(t, err.Error(), "load descriptor")
	left, readErr := os.ReadDir(scratchRoot)
	require.NoError(t, readErr)
	assert.Empty(t, left)
}

func TestLive_TemplateContextNamesTheScratchTreeAndTheRecorder(t *testing.T) {
	session, err := New(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, Options{})
	require.NoError(t, err)
	t.Cleanup(func() { session.Close(t.Context()) })

	templates := session.TemplateCtx("/tmp/step")

	assert.Equal(t, "/tmp/step", templates.Tmp)
	assert.Equal(t, session.cwd, templates.Cwd)
	assert.Equal(t, session.home, templates.CrowbarHome)
	assert.Equal(t, session.hooks.url, templates.HookBase)
	assert.Equal(t, session.hooks.path, templates.CrowbarBin)
	assert.Equal(t, "demo", templates.Provider)
	assert.Equal(t, conformanceID, templates.Segid)
}

func TestLive_TmpDirIsCreatedUnderTheScratchTree(t *testing.T) {
	session, err := New(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, Options{})
	require.NoError(t, err)
	t.Cleanup(func() { session.Close(t.Context()) })

	dir, err := session.TmpDir("boot")

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(session.scratch, "boot"), dir)
	assert.DirExists(t, dir)
}

func TestLive_ASpawnPlanFailureIsWrapped(t *testing.T) {
	session, err := New(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, Options{})
	require.NoError(t, err)
	t.Cleanup(func() { session.Close(t.Context()) })

	_, err = session.Spawn(t.Context(), t.TempDir(), nil)

	require.ErrorIs(t, err, errFactoryDown)
	assert.Contains(t, err.Error(), "spawn plan")
}
