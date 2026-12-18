package slashtext_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type mapCase struct {
	name      string
	body      string
	maxItems  int
	label     string
	wantLabel []string
	wantWarn  string
}

func runMapCase(
	t *testing.T,
	tc mapCase,
) {
	t.Helper()
	spec := textSectionSpec()
	spec.Pipeline.Item.Label = tc.label
	spec.MaxItems = tc.maxItems

	got, err := slashProbe(t, descriptorWith(spec), textSectionReply(t, tc.body))

	require.NoError(t, err)
	assert.Equal(t, tc.wantLabel, labelsOfKind(got, model.CatalogItemKindSkill))
	assert.Contains(t, strings.Join(got.Warnings, "|"), tc.wantWarn)
}

func TestSlashMap_Probe_MapsCandidatesToItems(t *testing.T) {
	tests := []mapCase{
		{
			name:      "identical candidates collapse to one item",
			body:      "- tool: one\n- tool: one",
			label:     "{name}",
			wantLabel: []string{"tool"},
		},
		{
			name:      "distinct candidates keep their order",
			body:      "- alpha: a\n- beta: b",
			label:     "{name}",
			wantLabel: []string{"alpha", "beta"},
		},
		{
			name:      "items beyond the ceiling are dropped with a warning",
			body:      "- alpha: a\n- beta: b\n- gamma: c",
			maxItems:  2,
			label:     "{name}",
			wantLabel: []string{"alpha", "beta"},
			wantWarn:  "truncated",
		},
		{
			name:      "an empty label drops the candidate",
			body:      "- alpha: a",
			label:     "",
			wantLabel: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runMapCase(t, tc)
		})
	}
}

func TestSlashMap_Probe_GivesEveryItemAStableIdentity(t *testing.T) {
	d := descriptorWith(textSectionSpec())
	exec := textSectionReply(t, "- tool: once")

	first, err := slashProbe(t, d, exec)
	require.NoError(t, err)
	second, err := slashProbe(t, d, exec)
	require.NoError(t, err)

	require.Len(t, first.Items, 1)
	require.Len(t, second.Items, 1)
	assert.NotEmpty(t, first.Items[0].ID)
	assert.Equal(t, first.Items[0].ID, second.Items[0].ID)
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

func realPaths() modelshape.ModelPaths {
	return modelshape.ModelPaths{Select: mapping.Select, Field: mapping.Field}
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
