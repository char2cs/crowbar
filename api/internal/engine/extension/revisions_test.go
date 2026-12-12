package extension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ slot.Revisions = (*extension.Revisions)(nil)

func TestRevisionsAdvance(t *testing.T) {
	r := newRig(t)
	revisions := extension.NewRevisions(r.ext)

	first := revisions.Advance(spaceOne)
	second := revisions.Advance(spaceOne)
	other := revisions.Advance(spaceTwo)

	assert.Equal(t, uint64(1), first)
	assert.Equal(t, uint64(2), second)
	assert.Equal(t, uint64(1), other)
}
