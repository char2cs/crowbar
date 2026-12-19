package local_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	oversizedPackage  = 33 << 20
	queuedPackageName = "demo-1.0.0.crowbar-ext"
	queuedRequestName = "uninstall-demo.json"
	wasmName          = "extension.wasm"
	manifestTemplate  = `manifest: 1
id: demo
name: Demo
version: 1.0.0
author: Tester
description: A demo extension.
world: crowbar:extension/extension@1.0.0
wasm: extension.wasm
ui: ui/
files:
%s
storage-version: 1
grants:
  - net: [example.org]
contributes:
  decorations: [row.badges]
  slots: [new-thread.footer]
  sidebars: [{ id: side, title: Side, icon: sidebar, entry: "ui/index.html#side" }]
events:
  emit: [demo.changed]
schedule:
  - { id: poll, every: 1m, while: space-open }
`
)

type fileKind int

const (
	goodPackage fileKind = iota
	notAPackage
	overTheLimit
	missingFile
)

func newLocal(
	home string,
) *local.Local {
	return local.New(home, filepath.Join(home, "extension.db"), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func queuedNames(
	t *testing.T,
	home string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func writeFile(
	t *testing.T,
	path string,
	content []byte,
) string {
	t.Helper()
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func packageOf(
	t *testing.T,
) string {
	t.Helper()
	files := map[string][]byte{
		wasmName:                     []byte("wasm-1.0.0"),
		"ui/index.html":              []byte("<html></html>"),
		"events/changed.schema.json": []byte(`{"type":"object"}`),
	}
	var listed []string
	for name, content := range files {
		digest := sha256.Sum256(content)
		listed = append(listed, "  "+name+": "+hex.EncodeToString(digest[:]))
	}
	files["crowbar.extension.yaml"] = []byte(fmt.Sprintf(manifestTemplate, strings.Join(listed, "\n")))
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return writeFile(t, filepath.Join(t.TempDir(), queuedPackageName), buffer.Bytes())
}

func (k fileKind) path(
	t *testing.T,
) string {
	t.Helper()
	dir := t.TempDir()
	switch k {
	case goodPackage:
		return packageOf(t)
	case notAPackage:
		return writeFile(t, filepath.Join(dir, "broken.crowbar-ext"), []byte("nope"))
	case overTheLimit:
		path := writeFile(t, filepath.Join(dir, "big.crowbar-ext"), nil)
		require.NoError(t, os.Truncate(path, oversizedPackage))
		return path
	case missingFile:
		return filepath.Join(dir, "gone.crowbar-ext")
	}
	return ""
}

type queueCase struct {
	name       string
	kind       fileKind
	want       local.Queued
	wantQueued []string
	wantExit   int
}

func TestQueue(t *testing.T) {
	tests := []queueCase{
		{name: "a good package is queued under its own name", kind: goodPackage, want: local.Queued{ID: "demo", Version: "1.0.0"}, wantQueued: []string{queuedPackageName}},
		{name: "a file that is not a package is refused", kind: notAPackage, wantExit: 10},
		{name: "a package over the limit is refused before any copy", kind: overTheLimit, wantExit: 10},
		{name: "a missing file fails", kind: missingFile, wantExit: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c queueCase) check(t *testing.T) {
	home := t.TempDir()

	got, err := newLocal(home).Queue(t.Context(), c.kind.path(t))

	require.Equal(t, c.want, got)
	require.Equal(t, c.wantQueued, queuedNames(t, home))
	if c.wantExit == 0 {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	require.Equal(t, c.wantExit, registry.ExitOf(err.Error()))
}

func TestRequestUninstall(t *testing.T) {
	home := t.TempDir()

	err := newLocal(home).RequestUninstall("demo", "1.0.0", "abc")

	require.NoError(t, err)
	require.Equal(t, []string{queuedRequestName}, queuedNames(t, home))
}

type authorCase struct {
	name      string
	installed bool
	want      string
}

type noCompiler struct{}

func (noCompiler) Compile(
	_ context.Context,
	_ []byte,
) (
	runtime.Module,
	error,
) {
	return nil, nil
}

func TestAuthor(t *testing.T) {
	tests := []authorCase{
		{name: "the installed manifest names its author", installed: true, want: "Tester"},
		{name: "nothing installed has no author"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c authorCase) check(t *testing.T) {
	home := t.TempDir()
	if c.installed {
		unpacker := bundle.NewUnpacker(home, declaration.Decoder(registry.Decode), noCompiler{})
		_, err := unpacker.Install(t.Context(), packageOf(t))
		require.NoError(t, err)
	}

	got, err := newLocal(home).Author("demo")

	require.NoError(t, err)
	require.Equal(t, c.want, got)
}
