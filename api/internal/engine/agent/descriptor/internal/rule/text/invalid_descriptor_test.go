package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
)

func TestApply_NilDescriptorIsInvalid(t *testing.T) {
	assert.ErrorIs(t, rule.Apply(nil), text.ErrInvalidDescriptor)
}
