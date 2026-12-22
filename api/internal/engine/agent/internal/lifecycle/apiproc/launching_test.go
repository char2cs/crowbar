package apiproc_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
)

func TestForkApiserveRejectsEmptyArgv(t *testing.T) {
	_, _, err := apiproc.ForkApiserve(apiproc.FakeBinPath{}, nil)
	require.Error(t, err)
}

func TestForkApiserveMissingExecutable(t *testing.T) {
	_, _, err := apiproc.ForkApiserve(apiproc.FakeBinPath{}, []string{"/nonexistent/crowbar-serve"})
	require.Error(t, err)
}
