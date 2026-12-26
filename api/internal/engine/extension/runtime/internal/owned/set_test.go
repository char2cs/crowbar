package owned

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestNewHoldsNothing(t *testing.T) {
	owner := New()
	require.False(t, owner.Held())
	require.NoError(t, owner.ReleaseAll(context.Background()))
}

func TestSetWrapKeepsMissingImportsNil(t *testing.T) {
	wrapped := New().Wrap(wit.Imports{})
	require.Nil(t, wrapped.Process)
	require.Nil(t, wrapped.Operations)
}
