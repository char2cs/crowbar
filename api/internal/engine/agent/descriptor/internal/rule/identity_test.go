package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
)

func TestIdentity_RejectsADescriptorWithoutAnID(t *testing.T) {
	d := valid()
	d.ID = ""

	err := rule.Apply(d)

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "missing id")
}
