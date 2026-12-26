package double_test

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestMain(m *testing.M) {
	double.Dispatch()
	os.Exit(m.Run())
}

func TestDispatchAnswersTheXToolsOfTheStubDisplay(t *testing.T) {
	tests := []struct {
		name     string
		arg      string
		wantText string
		minBytes int
	}{
		{"window manager check", "_NET_SUPPORTING_WM_CHECK", "window id # 0x400001", 0},
		{"screenshot", "-silent", "", 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			command := exec.CommandContext(t.Context(), os.Args[0], tc.arg)
			command.Env = append(os.Environ(), double.StubEnv+"="+double.StubXvfb)
			var out bytes.Buffer
			command.Stdout = &out
			require.NoError(t, command.Run())
			require.Contains(t, out.String(), tc.wantText)
			require.GreaterOrEqual(t, out.Len(), tc.minBytes)
		})
	}
}

func TestDispatchAnswersTheBusProbe(t *testing.T) {
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	command := exec.CommandContext(t.Context(), os.Args[0], "--print-address=3")
	command.Env = append(os.Environ(), double.StubEnv+"="+double.StubBus)
	command.ExtraFiles = []*os.File{writer}
	require.NoError(t, command.Start())
	t.Cleanup(func() { _ = command.Process.Kill(); _ = command.Wait() })
	require.NoError(t, writer.Close())
	buffer := make([]byte, len(double.StubBusAddress)+1)
	_, err = reader.Read(buffer)
	require.NoError(t, err)
	require.Equal(t, double.StubBusAddress+"\n", string(buffer))
}
