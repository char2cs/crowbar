package selection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func dialedSelection(sendModel map[string]any) *spec.Descriptor {
	d := withSelection(valid())
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{
		Protocol: "jsonrpc2", Delivery: api.DeliveryWebsocket, Format: api.FormatJSONRPCText,
		Connect: []string{"probe", "app-server"},
	}
	d.Runtime.API.ConnectMap.URL = "url"
	d.Model.Apply = nil
	d.Effort.Apply = nil
	sends := map[string]any{"context": "{context}"}
	for key, value := range sendModel {
		sends[key] = value
	}
	d.Events["prompt"] = event.Spec{Fresh: []payload.CallStep{{Send: sends}}}
	return d
}

func TestDialed_AcceptsAProviderOpeningWithTheSelectionsItDeclares(t *testing.T) {
	for _, tc := range []struct {
		name string
		send map[string]any
	}{
		{"placeholders sent as flat values", map[string]any{"model": "{model}", "effort": "{effort}"}},
		{"placeholders nested under a map", map[string]any{"opts": map[string]any{"model": "{model}", "effort": "{effort}"}}},
		{"placeholders nested in a list", map[string]any{"opts": []any{"{model}", "{effort}"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, rule.Apply(dialedSelection(tc.send)))
		})
	}
}

func TestDialed_RejectsAProviderThatNeverSendsADeclaredSelection(t *testing.T) {
	err := rule.Apply(dialedSelection(map[string]any{"effort": "{effort}"}))

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "model is declared but no step sends {model}")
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
