package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const (
	gitOwner   = extension.ID("git")
	lockReason = "Read-only: this branch is locked"
)

func TestMoveRefused_NamesTheExtensionAndKeepsTheSentinel(t *testing.T) {
	refused := refusal.MoveRefused{Extension: gitOwner, Reason: lockReason}

	assert.Equal(t, "git: "+lockReason, refused.Error())
	assert.ErrorIs(t, refused, refusal.ErrMoveRefused)
}
