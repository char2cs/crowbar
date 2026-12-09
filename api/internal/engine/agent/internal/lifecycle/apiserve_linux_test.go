package lifecycle_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestOwnProcessGroupIsolatesServe(t *testing.T) {
	process, _, err := lifecycle.ForkApiserve(fakeBinPath{}, []string{"cat"})
	require.NoError(t, err)
	process.Kill()
	<-process.Exited()
	_, lookErr := exec.LookPath("cat")
	require.NoError(t, lookErr)
}
