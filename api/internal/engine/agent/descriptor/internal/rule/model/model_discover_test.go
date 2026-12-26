package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func withAPIDiscover() *spec.Descriptor {
	d := withAPITransport(withModelDiscover(valid()))
	d.Runtime.API = api.Spec{
		Protocol: "jsonrpc2", Delivery: api.DeliveryWebsocket, Format: api.FormatJSONRPCText,
		Connect: []string{"probe", "attach"}, ConnectMap: wire.ConnectMap{URL: "url"},
		Handshake: session.HandshakeSpec{Call: "hello"},
	}
	d.Model.Discover.Command = nil
	d.Model.Discover.API = &discover.ModelDiscoverAPI{Call: "catalog.list"}
	d.Events = map[string]event.Spec{
		"prompt": {Fresh: []payload.CallStep{{Call: "session.new", Send: map[string]any{"pick": "{model}", "notes": "{context}"}}}},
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
			d.Runtime.API.Delivery = api.DeliveryStdio
			d.Model.APIApply = []inject.Step{passArg(map[string]any{"arg": "-c", "value": `m="{model}"`})}
		}, "needs websocket delivery"},
		"templated connect": {func(d *spec.Descriptor) { d.Runtime.API.Connect = []string{"probe", "{cwd}"} }, "fixed connect"},
		"selection unsent":  {func(d *spec.Descriptor) { d.Events = nil }, "no step sends {model}"},
	} {
		t.Run(name, func(t *testing.T) {
			d := withAPIDiscover()
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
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

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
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
			func(d *spec.Descriptor) { d.Model.Discover.KeepWhen = &discover.ModelFieldMatch{Equals: "list"} },
			"keep_when.field is required",
		},
		{
			"default_when with no field",
			func(d *spec.Descriptor) { d.Model.Discover.DefaultWhen = &discover.ModelFieldMatch{Equals: true} },
			"default_when.field is required",
		},
		{
			"current_id alongside default_when",
			func(d *spec.Descriptor) {
				d.Model.Discover.CurrentID = "{a}:{b}"
				d.Model.Discover.DefaultWhen = &discover.ModelFieldMatch{Field: "x", Equals: true}
			},
			"current_id and default_when are exclusive",
		},
		{
			"timeout above the ceiling",
			func(d *spec.Descriptor) { d.Model.Discover.TimeoutMS = discover.MaxModelDiscoverTimeoutMS + 1 },
			"timeout_ms must be between",
		},
		{
			"max_stdout_bytes above the ceiling",
			func(d *spec.Descriptor) {
				d.Model.Discover.MaxStdoutBytes = discover.MaxModelDiscoverMaxStdoutBytes + 1
			},
			"max_stdout_bytes must be between",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withModelDiscover(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func withAPITransport(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{
		Protocol: "jsonrpc2", Delivery: api.DeliveryStdio, Format: api.FormatNDJSON,
		Serve: []string{"probe", "app-server"},
	}
	return d
}
