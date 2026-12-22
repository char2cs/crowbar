package rule_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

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

func TestApply_AcceptsAValidDescriptor(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}

func TestApply_ADescriptorWithOnlyTheRequiredEventsIsValid(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}
