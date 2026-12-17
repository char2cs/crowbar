package runtime_test

import (
	goruntime "runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestNewThreadCPU_MeasuresTheCallingThread(t *testing.T) {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()

	cpu, err := runtime.NewThreadCPU()
	require.NoError(t, err)

	first, err := cpu.Used()
	require.NoError(t, err)
	second, err := cpu.Used()
	require.NoError(t, err)
	require.GreaterOrEqual(t, second, first)
}
