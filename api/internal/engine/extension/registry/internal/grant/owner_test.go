package grant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestOwner(t *testing.T) {
	grants, _ := newGrants()

	owner, err := grants.Owner("git:process:git")
	require.NoError(t, err)
	require.Equal(t, gitID, owner)

	_, err = grants.Owner("nothing")
	require.ErrorIs(t, err, grant.ErrUnknown)
}
