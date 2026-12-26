package prompt_test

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
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func openingSessions(send map[string]any) *spec.Descriptor {
	d := withWebsocket(valid())
	d.Events["prompt"] = event.Spec{
		Fresh: []payload.CallStep{{Call: "session.create", Send: send, Capture: map[string]string{"session_id": "id"}}},
	}
	return d
}

func TestContextChannel_AcceptsAnyDeclaredWayToHandASessionItsContext(t *testing.T) {
	for name, build := range map[string]func() *spec.Descriptor{
		"the creating call sends it": func() *spec.Descriptor {
			return openingSessions(map[string]any{"instructions": "{context}"})
		},
		"it leads the first prompt": func() *spec.Descriptor {
			d := openingSessions(map[string]any{"cwd": "{cwd}"})
			d.Inject = []inject.Spec{{At: "context", PromptLead: "{context}"}}
			return d
		},
		"a call hands it over": func() *spec.Descriptor {
			d := openingSessions(map[string]any{"cwd": "{cwd}"})
			d.Inject = []inject.Spec{{At: "context", Call: "inject_items"}}
			return d
		},
		"a provider that opens no session": func() *spec.Descriptor { return withWebsocket(valid()) },
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, rule.Apply(build()))
		})
	}
}

func TestContextChannel_RejectsASessionNothingHandsItsContext(t *testing.T) {
	err := rule.Apply(openingSessions(map[string]any{"cwd": "{cwd}"}))

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "{context}")
	assert.Contains(t, err.Error(), "prompt_lead")
}

func TestContextChannel_RejectsAPromptLeadThatCannotLeadAnything(t *testing.T) {
	for name, tc := range map[string]struct {
		step    inject.Spec
		wantMsg string
	}{
		"another moment":    {inject.Spec{At: "mcp", PromptLead: "{context}"}, "only for at: context"},
		"alongside a call":  {inject.Spec{At: "context", Call: "inject_items", PromptLead: "{context}"}, "pick one"},
		"naming no context": {inject.Spec{At: "context", PromptLead: "a fixed line"}, "never names {context}"},
	} {
		t.Run(name, func(t *testing.T) {
			d := openingSessions(map[string]any{"instructions": "{context}"})
			d.Inject = []inject.Spec{tc.step}

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func withWebsocket(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{
		Protocol: "jsonrpc", Delivery: api.DeliveryWebsocket, Format: api.FormatJSONRPCText,
		Connect:    []string{"agent-cli", "ws-ticket", "--json"},
		ConnectMap: wire.ConnectMap{URL: "url", Protocols: "protocols"},
		Handshake:  session.HandshakeSpec{Call: "hello"},
	}
	return d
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
