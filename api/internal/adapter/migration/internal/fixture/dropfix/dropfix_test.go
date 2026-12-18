package dropfix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/dropfix"
)

func TestCarriedBy_FindsByLabel(t *testing.T) {
	written := dropfix.NewRecordedDrop()

	_, found := dropfix.CarriedBy(written, "Push feat")

	assert.False(t, found)
}

func TestLegacyOperations_AreDatedAtTheDropMoment(t *testing.T) {
	ops := dropfix.LegacyOperations()

	assert.NotEmpty(t, ops)
	assert.True(t, dropfix.DropMoment().Equal(ops[0].CreatedAt))
	assert.Equal(t, "push rejected", dropfix.DropFailure().Message)
}
