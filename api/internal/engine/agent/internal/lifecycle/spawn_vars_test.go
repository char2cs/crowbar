package lifecycle_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestPermissionVarsNilDescriptor(t *testing.T) {
	require.Nil(t, lifecycle.PermissionVars(nil, "any"))
	require.Nil(t, lifecycle.PermissionVarsAfterLeaving(nil, "any"))
	require.Nil(t, lifecycle.PermissionVars(&spawn.AliasDescriptor{}, "any"))
}

func TestModelParts(t *testing.T) {
	require.Nil(t, lifecycle.ModelParts(nil, "a/b"))
	require.Nil(t, lifecycle.ModelParts(&spawn.AliasDescriptor{}, "a/b"))
}
