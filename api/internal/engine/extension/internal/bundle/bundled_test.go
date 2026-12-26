package bundle_test

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
)

func unreadable(
	t *testing.T,
	f fixture,
) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(f.build(t)), int64(len(f.build(t))))
	require.NoError(t, err)
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range reader.File {
		if entry.Name == manifestFile {
			require.NoError(t, writer.Copy(entry))
			continue
		}
		header := &zip.FileHeader{Name: entry.Name, Method: zip.Deflate, CompressedSize64: 1, UncompressedSize64: 1}
		header.SetMode(entry.Mode())
		member, err := writer.CreateRaw(header)
		require.NoError(t, err)
		_, err = member.Write([]byte{0xff})
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func TestBundledInstall_AnIntactInstallIsNotUnpackedOrCompiled(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, home := newBundledUnpacker(t, compiler)
	pkg := fixture{id: "git", version: "1.0.0", wasm: "wasm-"}
	first, err := unpacker.Install(context.Background(), pkg.build(t))
	require.NoError(t, err)
	before := treeOf(t, home)

	second, err := unpacker.Install(context.Background(), unreadable(t, pkg))

	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, first.Version, second.Version)
	require.Equal(t, before, treeOf(t, home))
	require.Len(t, compiler.seen, 1)
}

func changeFile(
	t *testing.T,
	installed string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(installed, assetFile), []byte("console.log(2)"), 0o600))
}

func loseFile(
	t *testing.T,
	installed string,
) {
	t.Helper()
	require.NoError(t, os.Remove(filepath.Join(installed, assetFile)))
}

func addFile(
	t *testing.T,
	installed string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(installed, "extra"), []byte("x"), 0o600))
}

func changeManifest(
	t *testing.T,
	installed string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(installed, manifestFile), []byte("{}"), 0o600))
}

func linkFile(
	t *testing.T,
	installed string,
) {
	t.Helper()
	asset := filepath.Join(installed, assetFile)
	copied := filepath.Join(filepath.Dir(installed), "copied")
	require.NoError(t, os.Rename(asset, copied))
	require.NoError(t, os.Symlink(copied, asset))
}

func untouched(
	*testing.T,
	string,
) {
}

type restoreCase struct {
	name    string
	damage  func(t *testing.T, installed string)
	version string
}

func TestBundledInstall_WhatDiffersIsRestored(t *testing.T) {
	tests := []restoreCase{
		{name: "a changed file", damage: changeFile, version: "1.0.0"},
		{name: "a missing file", damage: loseFile, version: "1.0.0"},
		{name: "an extra file", damage: addFile, version: "1.0.0"},
		{name: "a changed manifest", damage: changeManifest, version: "1.0.0"},
		{name: "a file turned into a link", damage: linkFile, version: "1.0.0"},
		{name: "a newer embedded version", damage: untouched, version: "1.1.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c restoreCase) check(t *testing.T) {
	compiler := &fakeCompiler{}
	unpacker, home := newBundledUnpacker(t, compiler)
	_, err := unpacker.Install(context.Background(), bundledPackage(t, "git", "1.0.0"))
	require.NoError(t, err)
	c.damage(t, filepath.Join(home, "git", "1.0.0"))

	_, err = unpacker.Install(context.Background(), bundledPackage(t, "git", c.version))

	require.NoError(t, err)
	require.Len(t, compiler.seen, 2)
	got, err := unpacker.Catalog.Current("git")
	require.NoError(t, err)
	require.Equal(t, c.version, got)
	fresh, freshHome := newBundledUnpacker(t, &fakeCompiler{})
	_, err = fresh.Install(context.Background(), bundledPackage(t, "git", c.version))
	require.NoError(t, err)
	require.Equal(t, treeOf(t, filepath.Join(freshHome, "git", c.version)), treeOf(t, filepath.Join(home, "git", c.version)))
}

func TestBundledInstall_AnIntactInstallStillRefusesABadPackage(t *testing.T) {
	tests := []struct {
		name string
		bad  fixture
	}{
		{name: "an unlisted member", bad: fixture{id: "git", version: "1.0.0", wasm: "wasm-", extra: map[string]string{"stray": "x"}}},
		{name: "a listed member missing", bad: fixture{id: "git", version: "1.0.0", wasm: "wasm-", omit: []string{assetFile}}},
		{name: "another id", bad: fixture{id: "demo", version: "1.0.0", wasm: "wasm-"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unpacker, _ := newBundledUnpacker(t, &fakeCompiler{})
			_, err := unpacker.Install(context.Background(), bundledPackage(t, "git", "1.0.0"))
			require.NoError(t, err)

			_, err = unpacker.Install(context.Background(), tt.bad.build(t))

			require.ErrorIs(t, err, archive.ErrRejected)
		})
	}
}

func TestInstall_AComponentThatCannotBeCachedIsNotABadPackage(t *testing.T) {
	full := &os.PathError{Op: "write", Path: "cache", Err: syscall.ENOSPC}
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{err: fmt.Errorf("compile: %w", full)})

	_, err := unpacker.Install(t.Context(), bundledPackage(t, "git", "1.0.0"))

	require.ErrorIs(t, err, syscall.ENOSPC)
	require.NotErrorIs(t, err, archive.ErrRejected)
	require.Equal(t, problem.Unavailable, problem.CodeOf(err))
	require.NoDirExists(t, filepath.Join(home, "git", "1.0.0"))
}

func TestInstall_AHomeThatCannotBeWrittenIsNotABadPackage(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	require.NoError(t, os.Chmod(home, 0o500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(home, 0o700)) })

	_, err := unpacker.Install(t.Context(), good("1.0.0").build(t))

	require.ErrorIs(t, err, os.ErrPermission)
	require.NotErrorIs(t, err, archive.ErrRejected)
	require.ErrorIs(t, err, archive.ErrUnwritten)
	require.Equal(t, problem.Forbidden, problem.CodeOf(err))
}
