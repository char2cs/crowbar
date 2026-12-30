package extension

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

type markedClock struct {
	system.Clock
}

func TestExtensionPorts_HandTheEngineTheBudgetClock(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeExtension()).Layers
	budgeted := &markedClock{}
	env.Budget = budgeted

	ports, _, err := extensionPorts(env, built)

	require.NoError(t, err)
	assert.Same(t, budgeted, ports.Clock)
}

func TestExtensionPorts_CarryTheHomeAndTheBoundLayers(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeExtension()).Layers

	ports, storage, err := extensionPorts(env, built)

	require.NoError(t, err)
	assert.NotNil(t, storage)
	assert.Equal(t, filepath.Join(env.Home.Root(), "extensions"), ports.Home)
	assert.NotNil(t, ports.Threads.Reader)
	assert.NotNil(t, ports.Operations.Starter)
	assert.NotNil(t, ports.Identifiers)
}

const (
	emptyComponent = "\x00asm\x0d\x00\x01\x00"
	stateManifest  = `manifest: 2
id: state
name: State
version: 1.0.0
author: Tester
description: An extension named after a core folder.
world: crowbar:extension/extension@1.1.0
wasm: extension.wasm
files:
  extension.wasm: %x
storage-version: 1
`
)

func packageNamedState(
	t *testing.T,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "state-1.0.0.crowbar-ext")
	file, err := os.Create(path)
	require.NoError(t, err)
	writer := zip.NewWriter(file)
	manifest := fmt.Sprintf(stateManifest, sha256.Sum256([]byte(emptyComponent)))
	for name, content := range map[string]string{"extension.wasm": emptyComponent, "crowbar.extension.yaml": manifest} {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	require.NoError(t, file.Close())
	return path
}

func TestExtensionPorts_RemovingAnExtensionNamedAfterACoreFolderLeavesItAlone(t *testing.T) {
	env := testEnv(t)
	built := openExtension(t, env).Layers
	kept := filepath.Join(env.Home.State(), "kept")
	require.NoError(t, os.MkdirAll(env.Home.State(), 0o700))
	require.NoError(t, os.WriteFile(kept, []byte("core data"), 0o600))
	installed, _, err := built.Extension.Package.Install(t.Context(), packageNamedState(t))
	require.NoError(t, err)

	require.NoError(t, built.Extension.Package.BeginRemoval(t.Context(), installed.ID))
	require.NoError(t, built.Extension.Package.Remove(t.Context(), installed.ID))

	assert.FileExists(t, kept)
}

const (
	doomedSpace = "space-1"
	ownerID     = extension.ID("git")
	wtKey       = folder.Key("wt")
)

type doomed struct {
	built    stack.Layers
	ports    wire.Ports
	worktree string
}

func seedDoomed(
	t *testing.T,
	path string,
) (
	seeded doomed,
) {
	t.Helper()
	env := testEnv(t)
	built := openExtension(t, env).Layers
	ports, _, err := extensionPorts(env, built)
	require.NoError(t, err)
	require.NoError(t, built.Repos.Space.Importer.Import(t.Context(), space.Space{ID: doomedSpace, Name: "s", Root: t.TempDir()}))
	held, err := ports.Folders.Writer.Upsert(t.Context(), ownerID, owned.Spec{
		SpaceID: doomedSpace,
		Key:     wtKey,
		Path:    path,
		State:   folder.State{Kind: folder.StateReady},
	}, 0)
	require.NoError(t, err)
	for _, spec := range []agent.ThreadSpec{
		{ID: "top", SpaceID: doomedSpace, Folder: held.ID, ProviderID: "claude"},
		{ID: "sub", SpaceID: doomedSpace, Folder: held.ID, ParentThread: "top", ProviderID: "claude"},
	} {
		_, err = built.Agent.ThreadEditor.Create(t.Context(), spec)
		require.NoError(t, err)
	}
	seeded = doomed{built: built, ports: ports, worktree: held.ID}
	require.Len(t, seeded.tree(t).Placements(), 2)
	return seeded
}

func (d doomed) tree(
	t *testing.T,
) (
	layout tree.Tree,
) {
	t.Helper()
	held, err := d.built.Repos.Folder.Tree(t.Context(), doomedSpace)
	require.NoError(t, err)
	return held.Tree
}

func TestExtensionPorts_DeletingAThreadTakesItsRowsBeforeItReturns(t *testing.T) {
	d := seedDoomed(t, filepath.Join(t.TempDir(), "gone"))

	require.NoError(t, d.ports.Threads.Deleter.Delete(t.Context(), "top"))

	assert.Empty(t, d.tree(t).Placements())
	require.NoError(t, d.ports.Folders.Writer.Remove(t.Context(), ownerID, doomedSpace, wtKey))
	_, held := d.tree(t).Folder(d.worktree)
	assert.False(t, held, "the owner's folder is removed, not detached")
}

func TestExtensionPorts_RemovingAFolderAfterItsThreadsLiftsAUserFolder(t *testing.T) {
	d := seedDoomed(t, t.TempDir())
	_, err := d.built.Repos.Folder.Create(t.Context(), doomedSpace, "users", d.worktree, "mine", 0)
	require.NoError(t, err)

	require.NoError(t, d.ports.Threads.Deleter.Delete(t.Context(), "top"))
	require.NoError(t, d.ports.Folders.Writer.Remove(t.Context(), ownerID, doomedSpace, wtKey))

	_, held := d.tree(t).Folder(d.worktree)
	assert.False(t, held)
	moved, found := d.tree(t).Folder("users")
	require.True(t, found)
	assert.Empty(t, moved.Parent)
}
