package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestSignalGroupTerminatesServe(t *testing.T) {
	process, _, err := lifecycle.ForkApiserve(fakeBinPath{}, []string{"cat"})
	require.NoError(t, err)
	process.Kill()
	select {
	case <-process.Exited():
	default:
		<-process.Exited()
	}
}
