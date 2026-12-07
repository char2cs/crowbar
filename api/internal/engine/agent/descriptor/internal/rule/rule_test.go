package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func expectApply(
	t *testing.T,
	d *spec.Descriptor,
	want string,
) {
	t.Helper()
	err := rule.Apply(d)
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), want)
}

func valid() (d *spec.Descriptor) {
	d = &spec.Descriptor{ID: "probe"}
	d.Spawn.Cmd = "probe-cli"
	d.Spawn.InteractiveRequired = true
	d.Runtime.Hooks.Format = "json"
	d.Events = map[string]spec.EventSpec{
		spec.HookSessionStart: {In: spec.WireRef{"SessionStart"}, Map: spec.FieldMap{"session_id": mapping.Paths("session_id")}},
		spec.HookTurnStop:     {In: spec.WireRef{"Stop"}, Map: spec.FieldMap{"message": mapping.Paths("last")}},
	}
	return d
}

func passArg(args map[string]any) spec.InjectStep {
	return spec.InjectStep{Verb: "pass_arg", Args: args}
}

func withPromptSubmit(d *spec.Descriptor) *spec.Descriptor {
	d.Session.Resume = &spec.ArgSpec{Arg: "--resume {id}"}
	d.Presentation.PromptSubmit = &spec.PromptSubmitSpec{
		Strategy: spec.DeliveryRestartTUI,
		Fresh:    []spec.InjectStep{passArg(map[string]any{"positional": "{message}"})},
		Resume:   []spec.InjectStep{passArg(map[string]any{"positional": "{message}"})},
	}
	return d
}

func withCatalog(d *spec.Descriptor) *spec.Descriptor {
	d.Presentation.SlashCatalog = &spec.SlashCatalogSpec{
		Completeness: spec.CatalogCompletenessComplete,
		Pipeline: spec.CatalogPipelineSpec{
			Adapter:     spec.CatalogAdapterJSONTextSection,
			Command:     []string{"debug", "prompt"},
			TextPath:    "content",
			StartMarker: "<s>",
			EndMarker:   "</s>",
			ItemPattern: `- (?P<name>\S+)`,
			Item:        spec.CatalogItemMapping{Label: "{name}", InsertText: "/{name} "},
		},
	}
	return d
}

func withSelection(d *spec.Descriptor) *spec.Descriptor {
	d.Model = &spec.ModelSpec{
		Available: []string{"sonnet", "opus"},
		Strategy:  spec.DeliveryRestartTUI,
		Apply:     []spec.InjectStep{passArg(map[string]any{"arg": "--model", "value": "{model}"})},
	}
	d.Effort = &spec.EffortSpec{
		Available: map[string][]string{spec.EffortFallbackKey: {"low", "high"}},
		Strategy:  spec.DeliveryRestartTUI,
		Apply:     []spec.InjectStep{passArg(map[string]any{"arg": "--effort", "value": "{effort}"})},
	}
	return d
}

func withAPITransport(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = spec.APISpec{
		Protocol: "jsonrpc2", Delivery: spec.APIDeliveryStdio, Format: spec.APIFormatNDJSON,
		Serve: []string{"probe", "app-server"},
	}
	return d
}

func withModelDiscover(d *spec.Descriptor) *spec.Descriptor {
	d.Model = &spec.ModelSpec{
		Discover: &spec.ModelDiscoverSpec{
			Command:   []string{"debug", "models"},
			Adapter:   spec.ModelDiscoverAdapterJSON,
			ItemsPath: "models[]",
			KeepWhen:  &spec.ModelFieldMatch{Field: "visibility", Equals: "list"},
			OrderBy:   "priority",
			Item: spec.ModelItemMapping{
				ID: "{slug}", Label: "{display_name}",
				Efforts: "supported_reasoning_levels[].effort", DefaultEffort: "{default_reasoning_level}",
			},
		},
		Strategy: spec.DeliveryRestartTUI,
		Apply:    []spec.InjectStep{passArg(map[string]any{"arg": "--model", "value": "{model}"})},
	}
	return d
}

func withModelManifest(d *spec.Descriptor) *spec.Descriptor {
	d.Model = &spec.ModelSpec{
		Manifest: &spec.ModelManifestSpec{
			URL:       "https://example.com/model-manifest.json",
			ItemsPath: "providers.test.models[]",
			KeepWhen:  &spec.ModelFieldMatch{Field: "status", Equals: "current"},
			Item: spec.ModelItemMapping{
				ID: "{id}", Label: "{label}", Efforts: "efforts[]",
			},
		},
		Strategy: spec.DeliveryRestartTUI,
		Apply:    []spec.InjectStep{passArg(map[string]any{"arg": "--model", "value": "{model}"})},
	}
	return d
}

func TestApply_AcceptsAValidDescriptor(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}

func TestApply_ADescriptorWithOnlyTheRequiredEventsIsValid(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}
