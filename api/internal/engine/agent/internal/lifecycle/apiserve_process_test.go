package lifecycle_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type fakeBinPath struct{}

func (fakeBinPath) Resolve(
	name string,
) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return name
	}
	return path
}

func TestForkApiserveRejectsEmptyArgv(t *testing.T) {
	_, _, err := lifecycle.ForkApiserve(fakeBinPath{}, nil)
	require.Error(t, err)
}

func TestForkApiserveMissingExecutable(t *testing.T) {
	_, _, err := lifecycle.ForkApiserve(fakeBinPath{}, []string{"/nonexistent/crowbar-serve"})
	require.Error(t, err)
}

func TestApiserveProcessKill(t *testing.T) {
	process, _, err := lifecycle.ForkApiserve(fakeBinPath{}, []string{"cat"})
	require.NoError(t, err)
	process.Kill()
	<-process.Exited()
	process.Kill()
}
