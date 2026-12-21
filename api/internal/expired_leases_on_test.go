//go:build testhooks

package internal

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type countingCounter struct {
	seen time.Time
}

func (c *countingCounter) CountExpired(
	_ context.Context,
	now time.Time,
) (
	int,
	error,
) {
	c.seen = now
	return 3, nil
}

type fixedClock struct {
	Clock
	at time.Time
}

func (c fixedClock) Now() time.Time {
	return c.at
}

func TestBindExpiredLeases(t *testing.T) {
	at := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	counter := &countingCounter{}
	var bound ExpiredLeases

	bindExpiredLeases(nil, counter, fixedClock{at: at})
	bindExpiredLeases(func(count ExpiredLeases) { bound = count }, counter, fixedClock{at: at})

	require.NotNil(t, bound)
	count, err := bound(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 3, count)
	assert.Equal(t, at, counter.seen)
}
