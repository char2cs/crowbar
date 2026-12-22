package extension

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtensionPorts_CarryTheHomeAndTheBoundLayers(t *testing.T) {
	env := testEnv(t)
	built := openSteps(t, env, beforeExtension()).Layers

	ports, storage, err := extensionPorts(env, built)

	require.NoError(t, err)
	assert.NotNil(t, storage)
	assert.Equal(t, filepath.Join(env.Home.Root(), "extensions"), ports.Home)
	assert.NotNil(t, ports.Threads.Reader)
	assert.NotNil(t, ports.Operations.Starter)
}

const (
	emptyComponent = "\x00asm\x0d\x00\x01\x00"
	coreManifest   = `manifest: 1
id: state
name: State
version: 1.0.0
author: Tester
description: An extension named after a core folder.
world: crowbar:extension/extension@1.0.0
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
	manifest := fmt.Sprintf(coreManifest, sha256.Sum256([]byte(emptyComponent)))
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
	installed, err := built.Extension.Install(t.Context(), packageNamedState(t))
	require.NoError(t, err)

	require.NoError(t, built.Extension.BeginRemoval(t.Context(), installed.ID))
	require.NoError(t, built.Extension.Remove(t.Context(), domainextension.ID("state")))

	assert.FileExists(t, kept)
}
