package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func dialedSelection(sendModel map[string]any) *spec.Descriptor {
	d := withSelection(valid())
	d.Runtime.Transport = "api"
	d.Runtime.API = spec.APISpec{
		Protocol: "jsonrpc2", Delivery: spec.APIDeliveryWebsocket, Format: spec.APIFormatJSONRPCText,
		Connect: []string{"probe", "app-server"},
	}
	d.Runtime.API.ConnectMap.URL = "url"
	d.Model.Apply = nil
	d.Effort.Apply = nil
	sends := map[string]any{"context": "{context}"}
	for key, value := range sendModel {
		sends[key] = value
	}
	d.Events["prompt"] = spec.EventSpec{Fresh: []spec.CallStep{{Send: sends}}}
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

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "model is declared but no step sends {model}")
}
