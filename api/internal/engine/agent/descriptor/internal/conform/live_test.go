package conform

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

var errFactoryDown = errors.New("factory down")

type stubFactory struct {
	err error
}

func (f stubFactory) Runtime(
	_ context.Context,
	_ *spec.Descriptor,
) (
	Runtime,
	error,
) {
	return Runtime{Spawner: failingPlanner{}}, f.err
}

type failingPlanner struct{}

func (failingPlanner) SpawnPlan(
	_ template.Values,
	_ []string,
	_ []spec.InjectStep,
) (
	*spawn.Plan,
	error,
) {
	return nil, errFactoryDown
}

func TestNewLive_PreparesAScratchTreeThatCloseRemoves(t *testing.T) {
	descriptor := &spec.Descriptor{ID: "demo"}

	session, err := newLive(t.Context(), stubFactory{}, descriptor, LiveOptions{})

	require.NoError(t, err)
	assert.DirExists(t, session.home)
	assert.DirExists(t, session.cwd)
	assert.Contains(t, session.cwd, session.scratch)
	assert.NotEmpty(t, session.hooks.url)
	session.close(t.Context())
	assert.NoDirExists(t, session.scratch)
}

func TestNewLive_AGivenWorkingDirectoryIsUsedAsIs(t *testing.T) {
	cwd := t.TempDir()

	session, err := newLive(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, LiveOptions{Cwd: cwd})
	require.NoError(t, err)
	t.Cleanup(func() { session.close(t.Context()) })

	assert.Equal(t, cwd, session.cwd)
	assert.NoDirExists(t, filepath.Join(session.scratch, workDirName))
}

func TestNewLive_AFactoryFailureLeavesNothingBehind(t *testing.T) {
	scratchRoot := t.TempDir()
	t.Setenv("TMPDIR", scratchRoot)

	_, err := newLive(t.Context(), stubFactory{err: errFactoryDown}, &spec.Descriptor{ID: "demo"}, LiveOptions{})

	require.ErrorIs(t, err, errFactoryDown)
	assert.Contains(t, err.Error(), "load descriptor")
	left, readErr := os.ReadDir(scratchRoot)
	require.NoError(t, readErr)
	assert.Empty(t, left)
}

func TestLive_TemplateContextNamesTheScratchTreeAndTheRecorder(t *testing.T) {
	session, err := newLive(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, LiveOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { session.close(t.Context()) })

	templates := session.templateCtx("/tmp/step")

	assert.Equal(t, "/tmp/step", templates.Tmp)
	assert.Equal(t, session.cwd, templates.Cwd)
	assert.Equal(t, session.home, templates.CrowbarHome)
	assert.Equal(t, session.hooks.url, templates.HookBase)
	assert.Equal(t, session.hooks.path, templates.CrowbarBin)
	assert.Equal(t, "demo", templates.Provider)
	assert.Equal(t, conformanceID, templates.Segid)
}

func TestLive_TmpDirIsCreatedUnderTheScratchTree(t *testing.T) {
	session, err := newLive(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, LiveOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { session.close(t.Context()) })

	dir, err := session.tmpDir("boot")

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(session.scratch, "boot"), dir)
	assert.DirExists(t, dir)
}

func TestLive_ASpawnPlanFailureIsWrapped(t *testing.T) {
	session, err := newLive(t.Context(), stubFactory{}, &spec.Descriptor{ID: "demo"}, LiveOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { session.close(t.Context()) })

	_, err = session.spawn(t.Context(), t.TempDir(), nil)

	require.ErrorIs(t, err, errFactoryDown)
	assert.Contains(t, err.Error(), "spawn plan")
}
