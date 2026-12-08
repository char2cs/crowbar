package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func withAPIDiscover() *spec.Descriptor {
	d := withAPITransport(withModelDiscover(valid()))
	d.Runtime.API = spec.APISpec{
		Protocol: "jsonrpc2", Delivery: spec.APIDeliveryWebsocket, Format: spec.APIFormatJSONRPCText,
		Connect: []string{"probe", "attach"}, ConnectMap: spec.ConnectMap{URL: "url"},
		Handshake: spec.HandshakeSpec{Call: "hello"},
	}
	d.Model.Discover.Command = nil
	d.Model.Discover.API = &spec.ModelDiscoverAPI{Call: "catalog.list"}
	d.Events = map[string]spec.EventSpec{
		"prompt": {Fresh: []spec.CallStep{{Call: "session.new", Send: map[string]any{"pick": "{model}", "notes": "{context}"}}}},
	}
	return d
}

func TestModelDiscover_AcceptsAnAPICallOnADialedProvider(t *testing.T) {
	require.NoError(t, rule.Apply(withAPIDiscover()))
}

func TestModelDiscover_RejectsTheBrokenAPIShapes(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		"no call":       {func(d *spec.Descriptor) { d.Model.Discover.API.Call = "" }, "api.call is required"},
		"and a command": {func(d *spec.Descriptor) { d.Model.Discover.Command = []string{"x"} }, "exactly one of command or api"},
		"stdio delivery": {func(d *spec.Descriptor) {
			d.Runtime.API.Delivery = spec.APIDeliveryStdio
			d.Model.APIApply = []spec.InjectStep{passArg(map[string]any{"arg": "-c", "value": `m="{model}"`})}
		}, "needs websocket delivery"},
		"templated connect": {func(d *spec.Descriptor) { d.Runtime.API.Connect = []string{"probe", "{cwd}"} }, "fixed connect"},
		"selection unsent":  {func(d *spec.Descriptor) { d.Events = nil }, "no step sends {model}"},
	} {
		t.Run(name, func(t *testing.T) {
			d := withAPIDiscover()
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestModelDiscover_AcceptsAWellFormedBlock(t *testing.T) {
	require.NoError(t, rule.Apply(withModelDiscover(valid())))
}

func TestModelDiscover_AdmitsABudgetCoveringAServerColdStart(t *testing.T) {
	d := withModelDiscover(valid())
	d.Model.Discover.TimeoutMS = 30_000

	require.NoError(t, rule.Apply(d))
}

func TestModelDiscover_RejectsAvailableAndDiscoverTogether(t *testing.T) {
	d := withModelDiscover(valid())
	d.Model.Available = []string{"gpt-6-astra"}

	err := rule.Apply(d)

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "mutually exclusive")
}

func TestModelDiscover_RejectsTheBrokenShapes(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{"no command", func(d *spec.Descriptor) { d.Model.Discover.Command = nil }, "command must be fixed non-empty argv"},
		{
			"templated command",
			func(d *spec.Descriptor) { d.Model.Discover.Command = []string{"{message}"} },
			"command must be fixed argv",
		},
		{
			"forbidden flag",
			func(d *spec.Descriptor) {
				d.Spawn.ForbidFlags = []string{"debug"}
			},
			"forbidden flag",
		},
		{"unsupported adapter", func(d *spec.Descriptor) { d.Model.Discover.Adapter = "xml" }, "unsupported adapter"},
		{"no items_path", func(d *spec.Descriptor) { d.Model.Discover.ItemsPath = "" }, "items_path is required"},
		{"no item id", func(d *spec.Descriptor) { d.Model.Discover.Item.ID = "" }, "requires id and label"},
		{"no item label", func(d *spec.Descriptor) { d.Model.Discover.Item.Label = "" }, "requires id and label"},
		{
			"keep_when with no field",
			func(d *spec.Descriptor) { d.Model.Discover.KeepWhen = &spec.ModelFieldMatch{Equals: "list"} },
			"keep_when.field is required",
		},
		{
			"default_when with no field",
			func(d *spec.Descriptor) { d.Model.Discover.DefaultWhen = &spec.ModelFieldMatch{Equals: true} },
			"default_when.field is required",
		},
		{
			"current_id alongside default_when",
			func(d *spec.Descriptor) {
				d.Model.Discover.CurrentID = "{a}:{b}"
				d.Model.Discover.DefaultWhen = &spec.ModelFieldMatch{Field: "x", Equals: true}
			},
			"current_id and default_when are exclusive",
		},
		{
			"timeout above the ceiling",
			func(d *spec.Descriptor) { d.Model.Discover.TimeoutMS = spec.MaxModelDiscoverTimeoutMS + 1 },
			"timeout_ms must be between",
		},
		{
			"max_stdout_bytes above the ceiling",
			func(d *spec.Descriptor) { d.Model.Discover.MaxStdoutBytes = spec.MaxModelDiscoverMaxStdoutBytes + 1 },
			"max_stdout_bytes must be between",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withModelDiscover(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
