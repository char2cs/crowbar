package text_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
)

func TestMentions_APlaceholderIsFoundAtAnyDepthOfTheOpeningStep(t *testing.T) {
	deep := map[string]any{"a": []any{map[string]any{"b": map[string]any{"c": "{effort}"}}}}
	require.NoError(t, rule.Apply(dialedSelection(map[string]any{"model": "{model}", "x": deep})))
}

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

func passArg(args map[string]any) inject.Step {
	return inject.Step{Verb: "pass_arg", Args: args}
}
