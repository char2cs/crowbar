package structure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestOwnerOff_NamesTheExtension(t *testing.T) {
	off := structure.RuleOwnerOff{Extension: gitOwner}

	assert.Equal(t, "git is off", off.Error())
	assert.ErrorIs(t, off, structure.ErrOwnerOff)
}
