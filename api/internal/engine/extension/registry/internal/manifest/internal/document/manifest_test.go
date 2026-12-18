package document_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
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
	assert.Equal(t, document.Limits{MemoryMiB: 64, CPUMs: map[string]int{"call": 50}}, got.Limits)
	assert.Equal(t, document.Grants{MCP: true, Net: []string{"a.com"}}, got.Grants)
	assert.Equal(t, document.FolderContribution{Owner: true, Rename: "alpha.rename"}, got.Contributes.Folders)
	assert.Equal(t, []document.Action{{ID: "alpha.open", Surface: "row", Opens: &document.Opens{Modal: "discard"}}}, got.Contributes.Actions)
	assert.Equal(t, []document.IDETab{{ID: "review", Title: "Review", Entry: "review.html"}}, got.Contributes.IDETabs)
	assert.Equal(t, []document.Modal{{ID: "discard", Title: "Discard", Entry: "discard.html", Size: "small", Params: []string{"folder"}}}, got.Contributes.Modals)
	assert.Equal(t, []document.Command{{ID: "alpha.cmd", Title: "Command"}}, got.Contributes.Commands)
	assert.Equal(t, []document.Setting{{Key: "alpha.compact", Type: "boolean"}}, got.Contributes.Settings)
	assert.Equal(t, []document.Tool{{Name: "status", Schema: "status.json", ReadOnly: true}}, got.Contributes.Tools)
	assert.Equal(t, document.Events{Subscribe: []string{"fs.changed"}, Emit: []string{"alpha.changed"}}, got.Events)
	assert.Equal(t, []document.ScheduleEntry{{ID: "poll", Every: "1m"}}, got.Schedule)
	assert.Equal(t, []document.Use{{Iface: "crowbar:forge/hosting@1.0.0"}}, got.Uses)
}
