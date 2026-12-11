package structure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestMoveRefused_NamesTheExtensionAndKeepsTheSentinel(t *testing.T) {
	refused := structure.MoveRefused{Extension: gitOwner, Reason: lockReason}

	assert.Equal(t, "git: "+lockReason, refused.Error())
	assert.ErrorIs(t, refused, structure.ErrMoveRefused)
}
