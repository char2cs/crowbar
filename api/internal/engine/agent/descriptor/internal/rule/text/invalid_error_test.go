package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
)

func TestApply_NilDescriptorIsInvalid(t *testing.T) {
	assert.ErrorIs(t, rule.Apply(nil), text.ErrInvalidDescriptor)
}

func TestInvalid_CarriesItsReasonApartFromTheDescriptor(t *testing.T) {
	err := text.Invalid("probe", "kind %q is unknown", "x")

	var invalid *text.InvalidError
	require.ErrorAs(t, err, &invalid)
	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Equal(t, `kind "x" is unknown`, invalid.Reason)
	require.EqualError(t, err, `agents: invalid descriptor "probe": kind "x" is unknown`)
	require.EqualError(t, text.Invalid("", "missing id"), "agents: invalid descriptor: missing id")
}

func TestMissingID_IsAnInvalidDescriptorWithoutAnID(t *testing.T) {
	err := text.MissingID()

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	require.ErrorIs(t, err, text.ErrMissingID)
	require.EqualError(t, err, "agents: invalid descriptor: missing id")
}
