package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestRecord_KeepsTheListedSpacesInInsertionOrder(t *testing.T) {
	s, _ := open(t)
	saveAll(t, s, space.Space{ID: "z", Order: 1}, space.Space{ID: "a", Order: 0})

	listed, err := s.List(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{"z", "a"}, []string{listed[0].ID, listed[1].ID})
	assert.Equal(t, []int{1, 0}, []int{listed[0].Order, listed[1].Order})
}
