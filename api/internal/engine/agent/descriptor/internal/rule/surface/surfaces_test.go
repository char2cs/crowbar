package surface_test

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
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestApply_DeclaringNoSurfacesIsValid(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}

func TestApply_AcceptsDeclaredSurfaces(t *testing.T) {
	d := valid()
	d.Surfaces = map[string]surface.Spec{
		surface.Chat:     {Channel: wire.ChannelHooks},
		surface.Terminal: {Channel: wire.ChannelHooks},
	}

	assert.NoError(t, rule.Apply(d))
}

func TestApply_RejectsAnUnknownSurfaceName(t *testing.T) {
	d := valid()
	d.Surfaces = map[string]surface.Spec{"bogus": {Channel: wire.ChannelHooks}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "unknown surface")
}

func TestApply_RejectsAnUnknownSurfaceChannel(t *testing.T) {
	d := valid()
	d.Surfaces = map[string]surface.Spec{surface.Chat: {Channel: "carrier-pigeon"}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "channel")
}

func TestApply_RejectsAnAPIChannelSurfaceWhenRuntimeDeclaresNoAPITransport(t *testing.T) {
	d := valid()
	d.Surfaces = map[string]surface.Spec{surface.Chat: {Channel: wire.ChannelAPI}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "no api transport")
}

func TestApply_RejectsATerminalSurfaceWhenTheDescriptorStructurallyHasNone(t *testing.T) {
	d := valid()
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{Protocol: "jsonrpc2"}
	d.Surfaces = map[string]surface.Spec{surface.Terminal: {Channel: wire.ChannelAPI}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "no terminal")
}

func TestApply_RejectsTerminalStartHereOnAnAPIChannelWithoutHotswap(t *testing.T) {
	d := valid()
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{Protocol: "jsonrpc2", Attach: []string{"probe", "resume", "{session_id}"}}
	d.Runtime.Hotswap = false
	d.Surfaces = map[string]surface.Spec{
		surface.Terminal: {Channel: wire.ChannelAPI, StartHere: true},
	}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "start_here")
}

func TestApply_AcceptsTerminalStartHereOnAnAPIChannelWithHotswap(t *testing.T) {
	d := valid()
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{Protocol: "jsonrpc2", Attach: []string{"probe", "resume", "{session_id}"}}
	d.Runtime.Hotswap = true
	d.Surfaces = map[string]surface.Spec{
		surface.Terminal: {Channel: wire.ChannelAPI, StartHere: true},
	}

	assert.NoError(t, rule.Apply(d))
}

func TestApply_AcceptsTerminalStartHereOnAHooksChannelWithoutHotswap(t *testing.T) {
	d := valid()
	d.Runtime.Hotswap = false
	d.Surfaces = map[string]surface.Spec{
		surface.Terminal: {Channel: wire.ChannelHooks, StartHere: true},
	}

	assert.NoError(t, rule.Apply(d))
}

func TestApply_AcceptsTerminalStartHereForAnAPITransportWithAHooksTerminal(t *testing.T) {
	d := valid()
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{Protocol: "jsonrpc2", Attach: []string{"probe", "resume", "{session_id}"}}
	d.Runtime.Hotswap = false
	d.Surfaces = map[string]surface.Spec{
		surface.Chat:     {Channel: wire.ChannelAPI, StartHere: true},
		surface.Terminal: {Channel: wire.ChannelHooks, StartHere: true},
	}

	assert.NoError(t, rule.Apply(d))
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
