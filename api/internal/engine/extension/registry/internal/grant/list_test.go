package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestList(t *testing.T) {
	grants, _ := newGrants()

	none, err := grants.List(context.Background(), gitID)
	require.NoError(t, err)
	require.Empty(t, none)

	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	listed, err := grants.List(context.Background(), gitID)
	require.NoError(t, err)
	require.Len(t, listed, 4)
}
