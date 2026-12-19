package launch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestPermissionVarsNilDescriptor(t *testing.T) {
	require.Nil(t, launch.PermissionVars(nil, "any"))
	require.Nil(t, launch.PermissionVarsAfterLeaving(nil, "any"))
	require.Nil(t, launch.PermissionVars(&spawn.AliasDescriptor{}, "any"))
}

func TestModelParts(t *testing.T) {
	require.Nil(t, launch.ModelParts(nil, "a/b"))
	require.Nil(t, launch.ModelParts(&spawn.AliasDescriptor{}, "a/b"))
}
