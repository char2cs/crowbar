package slashprobe_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const claudePluginList = `[
  {"id": "superpowers@claude-plugins-official", "enabled": true, "installPath": "/Users/example/.claude/plugins/cache/superpowers"},
  {"id": "empty-kit@claude-plugins-official", "enabled": true},
  {"id": "disabled-kit@claude-plugins-official", "enabled": false}
]`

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

const claudeEmptyKitDetails = `code-simplifier 1.0.0
  Agent that simplifies and refines code

Component inventory
  Skills (0)
  Agents (1)  code-simplifier
`

const codexPromptInput = `[
  {
    "role": "developer",
    "content": [
      {
        "type": "input_text",
        "text": "before\n<skills_instructions>\n## Skills\n- imagegen: Generate or edit images. (file: /Users/example/.codex/skills/.system/imagegen/SKILL.md)\n- plugin-management:plugin-management: Discover installed plugins and connections. (file: /Users/example/.codex/plugins/cache/plugin-management/SKILL.md)\n</skills_instructions>\nafter token=fixture-secret"
      }
    ]
  }
]`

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

type blockingExecutor struct{}

func (blockingExecutor) Command(
	*descriptor.Descriptor,
	string,
	probecmd.ModelProbeOptions,
	int,
) probecmd.ModelRunner {
	return blockingRunner{}
}

type blockingRunner struct{}

func (blockingRunner) Run(
	ctx context.Context,
	_ []string,
) (
	[]byte,
	error,
) {
	<-ctx.Done()
	return nil, ctx.Err()
}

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

func descriptorWith(spec *descriptor.SlashCatalogSpec) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "test"}
	d.Presentation.SlashCatalog = spec
	return d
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

func runNoCatalogueCase(
	t *testing.T,
	d *descriptor.Descriptor,
	want error,
) {
	t.Helper()
	_, err := slashProbe(t, d, &scriptedExecutor{})
	assert.ErrorIs(t, err, want)
}

func TestSlashProber_Probe_FailsWhenNoUsableCatalogueIsDeclared(t *testing.T) {
	unknown := descriptorWith(&descriptor.SlashCatalogSpec{
		Pipeline: descriptor.CatalogPipelineSpec{Adapter: "nope"},
	})
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		want error
	}{
		{name: "no descriptor", d: nil, want: capture.ErrCatalogUnsupported},
		{name: "no slash catalog", d: &descriptor.Descriptor{ID: "x"}, want: capture.ErrCatalogUnsupported},
		{name: "unknown adapter", d: unknown, want: capture.ErrCatalogMalformedOutput},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runNoCatalogueCase(t, tc.d, tc.want)
		})
	}
}

func runWorkdirCase(
	t *testing.T,
	cwd string,
) {
	t.Helper()
	prober := slashprobe.NewSlashProber(&scriptedExecutor{}, realPaths())
	_, err := prober.Probe(context.Background(), descriptorWith(inventorySpec()),
		probecmd.ModelProbeOptions{Cwd: cwd})
	assert.ErrorIs(t, err, capture.ErrCatalogInvalidWorkdir)
}

func TestSlashProber_Probe_RefusesAWorkdirThatIsNotAnAbsoluteExistingDirectory(t *testing.T) {
	tests := []struct {
		name string
		cwd  string
	}{
		{name: "empty", cwd: ""},
		{name: "relative", cwd: "relative/path"},
		{name: "missing", cwd: filepath.Join(t.TempDir(), "missing")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWorkdirCase(t, tc.cwd)
		})
	}
}

func TestSlashProber_Probe_ADeadlineIsReportedAsAProbeTimeout(t *testing.T) {
	spec := inventorySpec()
	spec.TimeoutMS = 1
	prober := slashprobe.NewSlashProber(blockingExecutor{}, realPaths())

	_, err := prober.Probe(context.Background(), descriptorWith(spec),
		probecmd.ModelProbeOptions{Cwd: t.TempDir()})

	assert.ErrorIs(t, err, capture.ErrProbeTimeout)
}

func TestSlashProber_Probe_ACallerCancellationIsNotATimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	prober := slashprobe.NewSlashProber(blockingExecutor{}, realPaths())

	_, err := prober.Probe(ctx, descriptorWith(inventorySpec()),
		probecmd.ModelProbeOptions{Cwd: t.TempDir()})

	require.ErrorIs(t, err, context.Canceled)
	assert.NotErrorIs(t, err, capture.ErrProbeTimeout)
}

func TestSlashProber_Probe_AFailedListKeepsTheBuiltinsWithAWarning(t *testing.T) {
	spec := inventorySpec()
	spec.Builtins = []descriptor.CatalogBuiltin{{Name: "compact", Description: "Free up context"}}

	got, err := slashProbe(t, descriptorWith(spec), &scriptedExecutor{})

	require.NoError(t, err)
	assert.Equal(t, []string{"/compact"}, labelsOfKind(got, model.CatalogItemKindBuiltin))
	assert.Contains(t, strings.Join(got.Warnings, "|"), "Plugin skills could not be listed")
}

func TestSlashProber_Probe_ListsOnlyEnabledClaudePluginSkills(t *testing.T) {
	exec := &scriptedExecutor{replies: map[string]string{
		"plugin list --json": claudePluginList,
		"plugin details superpowers@claude-plugins-official": claudeSuperpowersDetails,
		"plugin details empty-kit@claude-plugins-official":   claudeEmptyKitDetails,
	}}

	got, err := slashProbe(t, loadDescriptor(t, "claude"), exec)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"superpowers:brainstorming",
		"superpowers:systematic-debugging",
		"superpowers:writing-plans",
	}, labelsOfKind(got, model.CatalogItemKindSkill))
	assert.Equal(t, "claude", got.ProviderID)
	assert.Equal(t, string(descriptor.CatalogCompletenessPluginOnly), got.Completeness)
	assert.NotEmpty(t, got.Warnings, "a plugin-only inventory must say so")
	assert.False(t, exec.called("plugin details disabled-kit@claude-plugins-official"),
		"a disabled plugin must not be inspected")
}

func TestSlashProber_Probe_ReadsModelVisibleSkillsFromTheCodexPromptText(t *testing.T) {
	exec := &scriptedExecutor{replies: map[string]string{"debug prompt-input": codexPromptInput}}

	got, err := slashProbe(t, loadDescriptor(t, "codex"), exec)

	require.NoError(t, err)
	assert.Equal(t, []string{"imagegen", "plugin-management:plugin-management"},
		labelsOfKind(got, model.CatalogItemKindSkill))
	for _, item := range got.Items {
		assert.NotContains(t, item.Description, "/Users/",
			"a filesystem location must never reach a published catalogue")
	}
}

func realPaths() modelshape.ModelPaths {
	return modelshape.ModelPaths{Select: mapping.Select, Field: mapping.Field}
}

func loadDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}
