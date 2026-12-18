package boom_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
)

func TestErrIsMatchableWhenWrapped(t *testing.T) {
	require.True(t, errors.Is(fmt.Errorf("wrapped: %w", boom.Err), boom.Err))
	require.EqualError(t, boom.Err, "boom")
}
