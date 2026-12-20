//go:build testhooks

package internal

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/option"
)

type countingReader struct {
	operation.Reader
	seen time.Time
}

func (r *countingReader) CountExpired(
	_ context.Context,
	now time.Time,
) (
	int,
	error,
) {
	r.seen = now
	return 3, nil
}

type fixedClock struct {
	option.Clock
	at time.Time
}

func (c fixedClock) Now() time.Time {
	return c.at
}

func TestBindExpiredLeases(t *testing.T) {
	at := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	reader := &countingReader{}
	var bound option.ExpiredLeases

	bindExpiredLeases(nil, reader, fixedClock{at: at})
	bindExpiredLeases(func(count option.ExpiredLeases) { bound = count }, reader, fixedClock{at: at})

	require.NotNil(t, bound)
	count, err := bound(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 3, count)
	assert.Equal(t, at, reader.seen)
}
