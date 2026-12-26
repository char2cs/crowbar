package vocabulary_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestApply_DeclaringNoPerEventSurfacesIsValid(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}

func TestApply_AcceptsKnownPerEventSurfaces(t *testing.T) {
	d := valid()
	e := d.Events[runtimespec.HookTurnStop]
	e.Surfaces = []string{surface.Chat, surface.Terminal}
	d.Events[runtimespec.HookTurnStop] = e

	assert.NoError(t, rule.Apply(d))
}

func TestApply_RejectsAnUnknownPerEventSurface(t *testing.T) {
	d := valid()
	e := d.Events[runtimespec.HookTurnStop]
	e.Surfaces = []string{"underwater"}
	d.Events[runtimespec.HookTurnStop] = e

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "unknown surface")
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
