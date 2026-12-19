package apiproc_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiprocfix"
)

func TestForkApiserveRejectsEmptyArgv(t *testing.T) {
	_, _, err := apiproc.ForkApiserve(apiprocfix.FakeBinPath{}, nil)
	require.Error(t, err)
}

func TestForkApiserveMissingExecutable(t *testing.T) {
	_, _, err := apiproc.ForkApiserve(apiprocfix.FakeBinPath{}, []string{"/nonexistent/crowbar-serve"})
	require.Error(t, err)
}

func TestApiserveProcessKill(t *testing.T) {
	process, _, err := apiproc.ForkApiserve(apiprocfix.FakeBinPath{}, []string{"cat"})
	require.NoError(t, err)
	process.Kill()
	process.Kill()
}
