package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestForkApiserveRejectsEmptyArgv(t *testing.T) {
	_, _, err := lifecycle.ForkApiserve(nil)
	require.Error(t, err)
}

func TestForkApiserveMissingExecutable(t *testing.T) {
	_, _, err := lifecycle.ForkApiserve([]string{"/nonexistent/crowbar-serve"})
	require.Error(t, err)
}

func TestApiserveProcessKill(t *testing.T) {
	process, _, err := lifecycle.ForkApiserve([]string{"cat"})
	require.NoError(t, err)
	process.Kill()
	<-process.Exited()
	process.Kill()
}
