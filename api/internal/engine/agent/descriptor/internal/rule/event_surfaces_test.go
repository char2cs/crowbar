package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestApply_DeclaringNoPerEventSurfacesIsValid(t *testing.T) {
	require.NoError(t, rule.Apply(valid()))
}

func TestApply_AcceptsKnownPerEventSurfaces(t *testing.T) {
	d := valid()
	e := d.Events[spec.HookTurnStop]
	e.Surfaces = []string{spec.SurfaceChat, spec.SurfaceTerminal}
	d.Events[spec.HookTurnStop] = e

	assert.NoError(t, rule.Apply(d))
}

func TestApply_RejectsAnUnknownPerEventSurface(t *testing.T) {
	d := valid()
	e := d.Events[spec.HookTurnStop]
	e.Surfaces = []string{"underwater"}
	d.Events[spec.HookTurnStop] = e

	err := rule.Apply(d)

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "unknown surface")
}
