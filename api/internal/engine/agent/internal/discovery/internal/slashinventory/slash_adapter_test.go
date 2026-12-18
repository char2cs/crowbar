package slashinventory_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestSlashAdapter_Probe_TheTextSectionAdapterReadsTheMarkedBlock(t *testing.T) {
	got, err := slashProbe(t, descriptorWith(textSectionSpec()), textSectionReply(t, "- alpha: one"))

	require.NoError(t, err)
	assert.Equal(t, []string{"alpha"}, labelsOfKind(got, model.CatalogItemKindSkill))
}

func TestSlashAdapter_Probe_TheInventoryAdapterListsTheEnabledRows(t *testing.T) {
	exec := &scriptedExecutor{replies: map[string]string{
		"plugin list --json": oneEnabledPlugin,
		"plugin details a@x": claudeSuperpowersDetails,
	}}

	got, err := slashProbe(t, descriptorWith(inventorySpec()), exec)

	require.NoError(t, err)
	assert.Equal(t, []string{"a:brainstorming", "a:systematic-debugging", "a:writing-plans"},
		labelsOfKind(got, model.CatalogItemKindSkill))
}

func TestSlashAdapter_Probe_AnUnknownAdapterIsMalformed(t *testing.T) {
	spec := textSectionSpec()
	spec.Pipeline.Adapter = "unknown"

	_, err := slashProbe(t, descriptorWith(spec), &scriptedExecutor{})

	assert.ErrorIs(t, err, capture.ErrCatalogMalformedOutput)
}

func slashProbe(
	t *testing.T,
	d *descriptor.Descriptor,
	exec slashprobe.SlashExecutor,
) (
	model.SlashCatalog,
	error,
) {
	t.Helper()
	return slashProbeIn(t, t.TempDir(), d, exec)
}

func descriptorWith(spec *descriptor.SlashCatalogSpec) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "test"}
	d.Presentation.SlashCatalog = spec
	return d
}

func textSectionSpec() *descriptor.SlashCatalogSpec {
	return &descriptor.SlashCatalogSpec{
		Completeness: descriptor.CatalogCompletenessModelVisible,
		Pipeline: descriptor.CatalogPipelineSpec{
			Adapter:     descriptor.CatalogAdapterJSONTextSection,
			Command:     []string{"debug", "prompt-input"},
			TextPath:    "[].content[].text",
			StartMarker: "<skills_instructions>",
			EndMarker:   "</skills_instructions>",
			ItemPattern: `(?m)^- (?P<name>[^\r\n]+?):\s+(?P<description>.*?)(?:\s+\((?:file|orchestrator resource|environment resource|custom resource):[^\r\n]*\))?\r?$`,
			Item: descriptor.CatalogItemMapping{
				Label: "{name}", Description: "{description}", InsertText: "${name} ", Source: "model-visible",
			},
		},
	}
}

func textSectionReply(
	t *testing.T,
	body string,
) *scriptedExecutor {
	t.Helper()
	return &scriptedExecutor{replies: map[string]string{
		"debug prompt-input": promptJSON(t, "<skills_instructions>\n"+body+"\n</skills_instructions>"),
	}}
}

func labelsOfKind(
	cat model.SlashCatalog,
	kind string,
) (
	labels []string,
) {
	for _, item := range cat.Items {
		if item.Kind == kind {
			labels = append(labels, item.Label)
		}
	}
	return labels
}

type scriptedExecutor struct {
	mu      sync.Mutex
	replies map[string]string
	errs    map[string]error
	calls   []string
}

func (e *scriptedExecutor) Command(
	*descriptor.Descriptor,
	string,
	probecmd.ModelProbeOptions,
	int,
) probecmd.ModelRunner {
	return scriptedRunner{exec: e}
}

func (e *scriptedExecutor) record(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls = append(e.calls, key)
}

func (e *scriptedExecutor) called(key string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, c := range e.calls {
		if c == key {
			return true
		}
	}
	return false
}

const claudeSuperpowersDetails = `superpowers 6.3.0
  Core skills library for Claude Code: TDD, debugging, collaboration patterns, and proven techniques
  Source: superpowers@claude-plugins-official

Component inventory
  Skills (3)  brainstorming, systematic-debugging, writing-plans
  Agents (0)
  Hooks (1)  SessionStart  (harness-only — no model context cost)
  MCP servers (0)
  LSP servers (0)
`

func inventorySpec() *descriptor.SlashCatalogSpec {
	return &descriptor.SlashCatalogSpec{
		Completeness: descriptor.CatalogCompletenessPluginOnly,
		Pipeline: descriptor.CatalogPipelineSpec{
			Adapter:            descriptor.CatalogAdapterJSONInventoryDetails,
			Command:            []string{"plugin", "list", "--json"},
			RowsPath:           "[]",
			EnabledField:       "enabled",
			IDField:            "id",
			SourcePattern:      `^(?P<source>[^@]+)`,
			DetailCommand:      []string{"plugin", "details", "{id}"},
			DetailPattern:      `(?m)^[^\S\r\n]*Skills[^\S\r\n]+\(\d+\):?[^\S\r\n]+(?P<items>[^\r\n]+?)[^\S\r\n]*$`,
			DetailEmptyPattern: `(?m)^[^\S\r\n]*Skills[^\S\r\n]+\(0\)[^\S\r\n]*:?[^\S\r\n]*$`,
			DetailItemsGroup:   "items",
			DetailSeparator:    ",",
			Item: descriptor.CatalogItemMapping{
				Label: "{source}:{name}", InsertText: "/{source}:{name} ", Source: "{source}",
			},
		},
	}
}

func slashProbeIn(
	t *testing.T,
	cwd string,
	d *descriptor.Descriptor,
	exec slashprobe.SlashExecutor,
) (
	model.SlashCatalog,
	error,
) {
	t.Helper()
	prober := slashprobe.NewSlashProber(exec, realPaths())
	return prober.Probe(context.Background(), d, probecmd.ModelProbeOptions{Cwd: cwd})
}

func promptJSON(
	t *testing.T,
	text string,
) string {
	t.Helper()
	raw, err := json.Marshal([]any{
		map[string]any{"content": []any{map[string]any{"text": text}}},
	})
	require.NoError(t, err)
	return string(raw)
}

type scriptedRunner struct {
	exec *scriptedExecutor
}

func (r scriptedRunner) Run(
	_ context.Context,
	argv []string,
) (
	[]byte,
	error,
) {
	key := strings.Join(argv, " ")
	r.exec.record(key)
	if err, ok := r.exec.errs[key]; ok {
		return nil, err
	}
	if out, ok := r.exec.replies[key]; ok {
		return []byte(out), nil
	}
	return nil, errors.New("unscripted command: " + key)
}

func realPaths() modelshape.ModelPaths {
	return modelshape.ModelPaths{Select: mapping.Select, Field: mapping.Field}
}
