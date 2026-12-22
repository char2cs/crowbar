package ext

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/output"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	wasmName         = "extension.wasm"
	oversizedPackage = 33 << 20
	quietManifest    = `manifest: 1
id: demo
name: Demo
version: 1.0.0
author: Tester
description: A demo extension.
world: crowbar:extension/extension@1.0.0
wasm: extension.wasm
files:
  extension.wasm: %s
storage-version: 1
`
	installedReply = `{"success":true,"data":{"id":"quill","desired":"off","state":"off","version":"1.2.0"}}`
	demoQueuedName = "demo-1.0.0.crowbar-ext"
)

func writePackage(
	t *testing.T,
	name string,
	content []byte,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func demoPackage(
	t *testing.T,
) string {
	t.Helper()
	wasm := []byte("wasm")
	sum := sha256.Sum256(wasm)
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range map[string][]byte{
		wasmName:                 wasm,
		"crowbar.extension.yaml": []byte(fmt.Sprintf(quietManifest, hex.EncodeToString(sum[:]))),
	} {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return writePackage(t, demoQueuedName, buffer.Bytes())
}

func incomingNames(
	t *testing.T,
	home string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "extensions", "incoming"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestInstallThroughARunningEngine(t *testing.T) {
	r, held := withEngine(t, reply(installedReply))
	file := writePackage(t, "quill.crowbar-ext", []byte("x"))

	err := runInstall(t.Context(), r.deps, file)

	require.NoError(t, err)
	assert.Equal(t, "quill 1.2.0 off\n", r.out.String())
	assert.Equal(t, []seen{{method: "POST", path: "/v1/extensions", body: `{"path":"` + file + `"}`}}, held.seen())
	assert.Empty(t, incomingNames(t, r.home))
}

func TestInstallThroughARunningEngineAsJSON(t *testing.T) {
	r, _ := withEngine(t, reply(installedReply))
	r.deps.emit = output.JSON()

	err := runInstall(t.Context(), r.deps, writePackage(t, "quill.crowbar-ext", []byte("x")))

	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"quill","version":"1.2.0","state":"off"}`, r.out.String())
}

type refusalCase struct {
	message string
	want    int
}

func TestInstallRefusalsMapToTheirExitCodes(t *testing.T) {
	tests := []refusalCase{
		{"bad package: files: sha256 differs from files", 10},
		{"id is reserved: git", 11},
		{"downgrade refused: 1.0.0 is below installed 2.0.0", 12},
		{"needs a newer Crowbar: demo", 13},
		{"a different package with this version is installed: 1.0.0", 18},
		{"disk is full", 1},
	}
	for _, tc := range tests {
		t.Run(tc.message, tc.check)
	}
}

func (c refusalCase) check(t *testing.T) {
	r, _ := withEngine(t, reply(`{"success":false,"error":"`+c.message+`","code":"conflict"}`))

	err := runInstall(t.Context(), r.deps, writePackage(t, "x.crowbar-ext", []byte("x")))

	require.Error(t, err)
	assert.Equal(t, c.want, ExitCode(err))
	assert.Contains(t, err.Error(), c.message)
	assert.Empty(t, incomingNames(t, r.home))
}

func TestInstallOfAFileThatCannotBeReadExitsTwo(t *testing.T) {
	r := noEngine(t)

	err := runInstall(t.Context(), r.deps, filepath.Join(t.TempDir(), "gone.crowbar-ext"))

	require.Error(t, err)
	assert.Equal(t, 2, ExitCode(err))
	assert.Empty(t, incomingNames(t, r.home))
}

type queueCase struct {
	name       string
	file       string
	size       int64
	wantExit   int
	wantQueued []string
}

func TestInstallWithNoEngineQueuesTheCheckedPackage(t *testing.T) {
	tests := []queueCase{
		{name: "a good package", wantQueued: []string{demoQueuedName}},
		{name: "a file that is not a package", file: "nope", wantExit: 10},
		{name: "a package over 32 MiB is refused before any copy", size: oversizedPackage, wantExit: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c queueCase) path(
	t *testing.T,
) string {
	t.Helper()
	if c.file == "" && c.size == 0 {
		return demoPackage(t)
	}
	path := writePackage(t, "x.crowbar-ext", []byte(c.file))
	if c.size > 0 {
		require.NoError(t, os.Truncate(path, c.size))
	}
	return path
}

func (c queueCase) check(t *testing.T) {
	r := noEngine(t)

	err := runInstall(t.Context(), r.deps, c.path(t))

	assert.Equal(t, c.wantQueued, incomingNames(t, r.home))
	assert.NoFileExists(t, filepath.Join(r.home, extensionDatabase))
	if c.wantExit != 0 {
		require.Error(t, err)
		assert.Equal(t, c.wantExit, ExitCode(err))
		return
	}
	require.NoError(t, err)
	assert.Equal(t, "demo 1.0.0 queued\n", r.out.String())
}

func TestInstallWithNoEngineAsJSON(t *testing.T) {
	r := noEngine(t)
	r.deps.emit = output.JSON()

	err := runInstall(t.Context(), r.deps, demoPackage(t))

	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"demo","version":"1.0.0","state":"queued"}`, r.out.String())
}

func TestInstallingTheSameFileTwiceWithNoEngineStaysQueued(t *testing.T) {
	r := noEngine(t)
	file := demoPackage(t)

	require.NoError(t, runInstall(t.Context(), r.deps, file))
	require.NoError(t, runInstall(t.Context(), r.deps, file))

	assert.Equal(t, []string{demoQueuedName}, incomingNames(t, r.home))
}

func TestInstallQueuesUnderTheExtensionsFolderOfTheHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CROWBAR_HOME", root)
	cmd := &cobra.Command{Use: "x"}
	cmd.Flags().Bool(flagJSON, false, "")
	cmd.SetOut(io.Discard)
	deps, err := newSession(cmd)
	require.NoError(t, err)

	require.NoError(t, runInstall(t.Context(), deps, demoPackage(t)))

	assert.FileExists(t, filepath.Join(root, "extensions", "incoming", demoQueuedName))
	assert.NoDirExists(t, filepath.Join(root, "incoming"))
}

type outcomeCase struct {
	name string
	body string
	text string
	json string
}

func TestInstallPrintsTheOutcome(t *testing.T) {
	const record = `"id":"quill","state":"off","version":"1.2.0"`
	tests := []outcomeCase{
		{"installed", `"outcome":"installed"`, "quill 1.2.0 installed\n", `{"id":"quill","version":"1.2.0","state":"installed"}`},
		{"already installed", `"outcome":"already-installed"`, "quill 1.2.0 already-installed\n", `{"id":"quill","version":"1.2.0","state":"already-installed"}`},
		{"updated", `"outcome":"updated"`, "quill 1.2.0 updated\n", `{"id":"quill","version":"1.2.0","state":"updated"}`},
		{"awaiting review", `"outcome":"awaiting-review","stagedVersion":"2.0.0"`, "quill 2.0.0 awaiting-review\n", `{"id":"quill","version":"2.0.0","state":"awaiting-review"}`},
		{"no outcome", `"desired":"disabled"`, "quill 1.2.0 off\n", `{"id":"quill","version":"1.2.0","state":"off"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"success":true,"data":{` + record + `,` + tc.body + `}}`
			asText, _ := withEngine(t, reply(body))
			asJSON, _ := withEngine(t, reply(body))
			asJSON.deps.emit = output.JSON()
			file := writePackage(t, "quill.crowbar-ext", []byte("x"))

			require.NoError(t, runInstall(t.Context(), asText.deps, file))
			require.NoError(t, runInstall(t.Context(), asJSON.deps, file))

			assert.Equal(t, tc.text, asText.out.String())
			assert.JSONEq(t, tc.json, asJSON.out.String())
		})
	}
}
