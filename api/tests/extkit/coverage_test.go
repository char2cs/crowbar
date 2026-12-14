package extkit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const fullManifest = `id: full
version: 1.0.0
provides: [crowbar:forge/hosting@1.0.0]
uses:
  - iface: crowbar:forge/hosting@1.0.0
events:
  subscribe: [space.opened]
  emit: [full.changed]
contributes:
  folders: { owner: true }
  decorations: [row.subtitle, row.badges, thread-header.chips, thread.notices]
  actions:
    - { id: a, surface: row, placement: hover }
    - { id: b, surface: row, placement: menu }
    - { id: c, surface: space, placement: menu }
    - { id: d, surface: composer, placement: menu }
  slots: [new-thread.footer]
  constraints: [move, file-write]
  views:
    - { id: v, for: folder }
    - { id: w, for: thread }
  commands:
    - { id: x, keybinding: mod+3 }
  modals: [{ id: m }]
  ide-tabs: [{ id: t }]
  sidebars: [{ id: s }]
  attachment-types: [{ id: n }]
  block-renderers: [{ lang: l }]
  settings: [{ key: k }]
  tools: [{ name: u }]
`

const fullGuest = "folders::upsert(); folders::list(); storage::set(); storage::get(); process::run(); child.read();"

const fullPage = "import { request, popShellMenu } from '@crowbar/pane-sdk'; request('a'); popShellMenu();"

const fullWorld = "package crowbar:extension@1.0.0;\nworld extension {\n  import folders; import storage; import process;\n  import wasi:clocks/wall-clock@0.2.0;\n  export guest;\n}\n"

func fullInterfaces() map[string]string {
	return map[string]string{
		"folders.wit": "interface folders {\n  upsert: func() -> string;\n  %list: func();\n}\n",
		"storage.wit": "interface storage {\n  get: func();\n  set: func();\n}\n",
		"process.wit": "interface process {\n  resource child {\n    read: func();\n  }\n  run: func();\n}\n",
	}
}

func writeWit(
	t *testing.T,
	world string,
	interfaces map[string]string,
) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "world.wit"), []byte(world), 0o600))
	for name, body := range interfaces {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	return dir
}

func writeSample(
	t *testing.T,
	manifest string,
	guest string,
	page string,
) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "crowbar.extension.yaml"), []byte(manifest), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "lib.rs"), []byte(guest), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "ui"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ui", "page.js"), []byte(page), 0o600))
	return dir
}

func fullWit(
	t *testing.T,
) string {
	t.Helper()
	return writeWit(t, fullWorld, fullInterfaces())
}

func TestCoverage(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		guest    string
		page     string
		missing  []string
	}{
		{name: "a sample that exercises the whole inventory", manifest: fullManifest, guest: fullGuest, page: fullPage},
		{
			name:     "a surface no sample declares",
			manifest: strings.Replace(fullManifest, "  slots: [new-thread.footer]\n", "", 1),
			guest:    fullGuest,
			page:     fullPage,
			missing:  []string{"surface new-thread.footer"},
		},
		{
			name:     "a WIT function no sample calls",
			manifest: fullManifest,
			guest:    strings.Replace(fullGuest, "storage::set();", "", 1),
			page:     fullPage,
			missing:  []string{"import storage::set"},
		},
		{
			name:     "a resource method no sample calls",
			manifest: fullManifest,
			guest:    strings.Replace(fullGuest, "child.read();", "", 1),
			page:     fullPage,
			missing:  []string{"import process::read"},
		},
		{
			name:     "a page that never opens a shell menu",
			manifest: fullManifest,
			guest:    fullGuest,
			page:     "request('a');",
			missing:  []string{"surface shell menu from a page"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := extkit.Coverage(fullWit(t), []string{writeSample(t, tt.manifest, tt.guest, tt.page)})
			requireMissing(t, err, tt.missing)
		})
	}
}

func requireMissing(
	t *testing.T,
	err error,
	missing []string,
) {
	t.Helper()
	if len(missing) == 0 {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, extkit.ErrUncovered)
	for _, name := range missing {
		require.ErrorContains(t, err, name)
	}
}

func TestCoverageAcrossSamples(t *testing.T) {
	half := strings.Split(fullManifest, "contributes:")[0]
	provider := writeSample(t, half, fullGuest, fullPage)
	rest := "id: rest\nversion: 1.0.0\ncontributes:" + strings.Split(fullManifest, "contributes:")[1]
	consumer := writeSample(t, rest, "", "")
	require.NoError(t, extkit.Coverage(fullWit(t), []string{provider, consumer}))
}

func TestCoverageOverTheSamples(t *testing.T) {
	var samples []string
	for _, name := range []string{"consumer", "panel", "provider", "workflow"} {
		samples = append(samples, filepath.Join("testdata", name))
	}
	samples = append(samples, filepath.Join("..", "..", "..", "extensions", "git"))
	require.NoError(t, extkit.Coverage(filepath.Join("..", "..", "wit", "crowbar-extension@1"), samples))
}
