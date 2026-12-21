package spawnstep_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestPermissionVarsNilDescriptor(t *testing.T) {
	require.Nil(t, spawnstep.PermissionVars(nil, "any"))
	require.Nil(t, spawnstep.PermissionVarsAfterLeaving(nil, "any"))
	require.Nil(t, spawnstep.PermissionVars(&spawn.AliasDescriptor{}, "any"))
}

func TestModelParts(t *testing.T) {
	require.Nil(t, spawnstep.ModelParts(nil, "a/b"))
	require.Nil(t, spawnstep.ModelParts(&spawn.AliasDescriptor{}, "a/b"))
}
