package procenv_test

import (
	"os"
	osexec "os/exec"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"

	"github.com/stretchr/testify/assert"
)

func TestIsolateProcessGroup_PutsTheChildInItsOwnGroup(t *testing.T) {
	cmd := osexec.CommandContext(t.Context(), "true")

	procenv.IsolateProcessGroup(cmd)

	assert.True(t, cmd.SysProcAttr.Setpgid)
}

func TestKillProcessTree_NoProcessIsAlreadyDone(t *testing.T) {
	assert.ErrorIs(t, procenv.KillProcessTree(nil), os.ErrProcessDone)
}

func TestKillProcessTree_KillsTheGroupLeader(t *testing.T) {
	cmd := osexec.CommandContext(t.Context(), "sleep", "30")
	procenv.IsolateProcessGroup(cmd)
	assert.NoError(t, cmd.Start())

	assert.NoError(t, procenv.KillProcessTree(cmd.Process))

	assert.Error(t, cmd.Wait())
}
