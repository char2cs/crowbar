package apiproc_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
)

func TestForkApiserveRejectsEmptyArgv(t *testing.T) {
	_, _, err := apiproc.ForkApiserve(apiproc.FakeBinPath{}, nil, nil)
	require.Error(t, err)
}

func TestForkApiserveMissingExecutable(t *testing.T) {
	_, _, err := apiproc.ForkApiserve(apiproc.FakeBinPath{}, []string{"/nonexistent/crowbar-serve"}, nil)
	require.Error(t, err)
	require.Equal(t, problem.FailedDependency, problem.Of(err).Code)
	require.Equal(t, "Crowbar couldn’t find the crowbar-serve command on this machine. "+
		"Install it and make sure it’s on your PATH, then try again.", problem.Of(err).Message)
}
