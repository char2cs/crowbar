package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
)

func TestOwnerOff_NamesTheExtension(t *testing.T) {
	off := refusal.RuleOwnerOff{Extension: gitOwner}

	assert.Equal(t, "git is off", off.Error())
	assert.ErrorIs(t, off, refusal.ErrOwnerOff)
}
