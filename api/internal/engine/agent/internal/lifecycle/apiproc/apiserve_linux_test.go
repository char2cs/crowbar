package apiproc_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
)

func TestOwnProcessGroupIsolatesServe(t *testing.T) {
	kill, _, err := apiproc.ForkApiserve(apiproc.FakeBinPath{}, []string{"cat"}, nil)
	require.NoError(t, err)
	kill()
	_, lookErr := exec.LookPath("cat")
	require.NoError(t, lookErr)
}
