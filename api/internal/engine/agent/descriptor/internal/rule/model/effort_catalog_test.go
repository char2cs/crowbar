package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestEffortCatalog_AcceptsEmptyAvailableWhenModelDiscoverDeclared(t *testing.T) {
	d := withModelDiscover(valid())
	d.Effort = &modelspec.EffortSpec{
		Strategy: prompt.DeliveryRestartTUI,
		Apply:    []inject.Step{passArg(map[string]any{"arg": "--effort", "value": "{effort}"})},
	}

	require.NoError(t, rule.Apply(d), "efforts come from the same probe as model.discover — no static map needed")
}

func TestEffortCatalog_AcceptsEmptyAvailableWhenModelManifestDeclared(t *testing.T) {
	d := withModelManifest(valid())
	d.Effort = &modelspec.EffortSpec{
		Strategy: prompt.DeliveryRestartTUI,
		Apply:    []inject.Step{passArg(map[string]any{"arg": "--effort", "value": "{effort}"})},
	}

	require.NoError(t, rule.Apply(d), "efforts come from the same manifest rows as the model list — no static map needed")
}

func TestSelection_ReportsTheSameBadKeyEveryRun(t *testing.T) {
	for range 20 {
		d := withSelection(valid())
		d.Effort.Available = map[string][]string{"a": {}, "z": {}}
		err := rule.Apply(d)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `effort.available["a"] is empty`)
	}
}

func passArg(args map[string]any) inject.Step {
	return inject.Step{Verb: "pass_arg", Args: args}
}

func valid() (d *spec.Descriptor) {
	d = &spec.Descriptor{ID: "probe"}
	d.Spawn.Cmd = "probe-cli"
	d.Spawn.InteractiveRequired = true
	d.Runtime.Hooks.Format = "json"
	d.Events = map[string]event.Spec{
		runtimespec.HookSessionStart: {In: wire.Ref{"SessionStart"}, Map: wire.FieldMap{"session_id": expr.Paths("session_id")}},
		runtimespec.HookTurnStop:     {In: wire.Ref{"Stop"}, Map: wire.FieldMap{"message": expr.Paths("last")}},
	}
	return d
}

func withModelManifest(d *spec.Descriptor) *spec.Descriptor {
	d.Model = &modelspec.Spec{
		Manifest: &modelspec.ManifestSpec{
			URL:       "https://example.com/model-manifest.json",
			ItemsPath: "providers.test.models[]",
			KeepWhen:  &discover.ModelFieldMatch{Field: "status", Equals: "current"},
			Item: discover.ModelItemMapping{
				ID: "{id}", Label: "{label}", Efforts: "efforts[]",
			},
		},
		Strategy: prompt.DeliveryRestartTUI,
		Apply:    []inject.Step{passArg(map[string]any{"arg": "--model", "value": "{model}"})},
	}
	return d
}

func withModelDiscover(d *spec.Descriptor) *spec.Descriptor {
	d.Model = &modelspec.Spec{
		Discover: &discover.ModelDiscoverSpec{
			Command:   []string{"debug", "models"},
			Adapter:   discover.ModelDiscoverAdapterJSON,
			ItemsPath: "models[]",
			KeepWhen:  &discover.ModelFieldMatch{Field: "visibility", Equals: "list"},
			OrderBy:   "priority",
			Item: discover.ModelItemMapping{
				ID: "{slug}", Label: "{display_name}",
				Efforts: "supported_reasoning_levels[].effort", DefaultEffort: "{default_reasoning_level}",
			},
		},
		Strategy: prompt.DeliveryRestartTUI,
		Apply:    []inject.Step{passArg(map[string]any{"arg": "--model", "value": "{model}"})},
	}
	return d
}

func withSelection(d *spec.Descriptor) *spec.Descriptor {
	d.Model = &modelspec.Spec{
		Available: []string{"sonnet", "opus"},
		Strategy:  prompt.DeliveryRestartTUI,
		Apply:     []inject.Step{passArg(map[string]any{"arg": "--model", "value": "{model}"})},
	}
	d.Effort = &modelspec.EffortSpec{
		Available: map[string][]string{modelspec.EffortFallbackKey: {"low", "high"}},
		Strategy:  prompt.DeliveryRestartTUI,
		Apply:     []inject.Step{passArg(map[string]any{"arg": "--effort", "value": "{effort}"})},
	}
	return d
}
