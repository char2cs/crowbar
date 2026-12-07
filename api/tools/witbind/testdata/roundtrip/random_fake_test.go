//go:build roundtrip

package roundtrip

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRandomFake(t *testing.T) {
	fake := newRandomFake()
	got, err := fake.GetRandomBytes(context.Background(), 4)
	require.NoError(t, err)
	assert.Equal(t, []uint8{1, 2, 3, 4}, got)
	number, err := fake.GetRandomU64(context.Background())
	require.NoError(t, err)
	assert.Equal(t, uint64(math.MaxUint64), number)
}
