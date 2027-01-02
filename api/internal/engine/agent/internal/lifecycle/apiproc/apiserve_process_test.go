package apiproc_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
)

func TestApiserveProcessKill(t *testing.T) {
	kill, _, err := apiproc.ForkApiserve(apiproc.FakeBinPath{}, []string{"cat"}, nil)
	require.NoError(t, err)
	kill()
	kill()
}
