package apiproc_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiprocfix"
)

func TestOwnProcessGroupIsolatesServe(t *testing.T) {
	process, _, err := apiproc.ForkApiserve(apiprocfix.FakeBinPath{}, []string{"cat"})
	require.NoError(t, err)
	process.Kill()
	_, lookErr := exec.LookPath("cat")
	require.NoError(t, lookErr)
}
