package fake

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

const FullManifest = `id: full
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

const FullGuest = "folders::upsert(); folders::list(); storage::set(); storage::get(); process::run(); child.read();"

const FullPage = "import { request, popShellMenu } from '@crowbar/pane-sdk'; request('a'); popShellMenu();"

const fullWorld = "package crowbar:extension@1.0.0;\nworld extension {\n  import folders; import storage; import process;\n  import wasi:clocks/wall-clock@0.2.0;\n  export guest;\n}\n"

func FullInterfaces() map[string]string {
	return map[string]string{
		"folders.wit": "interface folders {\n  upsert: func() -> string;\n  %list: func();\n}\n",
		"storage.wit": "interface storage {\n  get: func();\n  set: func();\n}\n",
		"process.wit": "interface process {\n  resource child {\n    read: func();\n  }\n  run: func();\n}\n",
	}
}

func WriteWit(
	t *testing.T,
	state string,
	interfaces map[string]string,
) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "world.wit"), []byte(state), config.FileMode))
	for name, body := range interfaces {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), config.FileMode))
	}
	return dir
}

func WriteSample(
	t *testing.T,
	spec string,
	guest string,
	page string,
) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "crowbar.extension.yaml"), []byte(spec), config.FileMode))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), config.DirMode))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "lib.rs"), []byte(guest), config.FileMode))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "ui"), config.DirMode))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ui", "page.js"), []byte(page), config.FileMode))
	return dir
}

func FullWit(
	t *testing.T,
) string {
	t.Helper()
	return WriteWit(t, fullWorld, FullInterfaces())
}
