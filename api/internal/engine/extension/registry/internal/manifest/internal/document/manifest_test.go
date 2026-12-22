package document_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/trigger"
)

const sample = `
manifest: 1
id: alpha
name: Alpha
version: 1.2.3
limits: {memory-mib: 64, cpu-ms: {call: 50}}
grants: [mcp, {net: [a.com]}]
contributes:
  folders: {owner: true, rename: alpha.rename}
  actions:
    - {id: alpha.open, surface: row, opens: {modal: discard}}
  ide-tabs: [{id: review, title: Review, entry: review.html}]
  modals: [{id: discard, title: Discard, entry: discard.html, size: small, params: [folder]}]
  commands: [{id: alpha.cmd, title: Command}]
  settings: [{key: alpha.compact, type: boolean}]
  tools: [{name: status, schema: status.json, read-only: true}]
events: {subscribe: [fs.changed], emit: [alpha.changed]}
schedule: [{id: poll, every: 1m}]
provides: [crowbar:forge/hosting@1.0.0]
uses: [{iface: crowbar:forge/hosting@1.0.0}]
`

func TestManifestDecodesEveryDeclaredSection(t *testing.T) {
	var got document.Manifest

	require.NoError(t, yaml.Unmarshal([]byte(sample), &got))

	assert.Equal(t, "alpha", got.ID)
	assert.Equal(t, identity.Limits{MemoryMiB: 64, CPUMs: map[string]int{"call": 50}}, got.Limits)
	assert.Equal(t, permission.Grants{MCP: true, Net: []string{"a.com"}}, got.Grants)
	assert.Equal(t, folder.Contribution{Owner: true, Rename: "alpha.rename"}, got.Contributes.Folders)
	assert.Equal(t, []action.Declaration{{ID: "alpha.open", Surface: "row", Opens: &open.Targets{Modal: "discard"}}}, got.Contributes.Actions)
	assert.Equal(t, []page.IDETab{{ID: "review", Title: "Review", Entry: "review.html"}}, got.Contributes.IDETabs)
	assert.Equal(t, []page.Modal{{ID: "discard", Title: "Discard", Entry: "discard.html", Size: "small", Params: []string{"folder"}}}, got.Contributes.Modals)
	assert.Equal(t, []action.Command{{ID: "alpha.cmd", Title: "Command"}}, got.Contributes.Commands)
	assert.Equal(t, []setting.Declaration{{Key: "alpha.compact", Type: "boolean"}}, got.Contributes.Settings)
	assert.Equal(t, []action.Tool{{Name: "status", Schema: "status.json", ReadOnly: true}}, got.Contributes.Tools)
	assert.Equal(t, trigger.Events{Subscribe: []string{"fs.changed"}, Emit: []string{"alpha.changed"}}, got.Events)
	assert.Equal(t, []trigger.ScheduleEntry{{ID: "poll", Every: "1m"}}, got.Schedule)
	assert.Equal(t, []interop.Use{{Iface: "crowbar:forge/hosting@1.0.0"}}, got.Uses)
}
