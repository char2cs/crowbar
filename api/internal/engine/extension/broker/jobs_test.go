package broker_test

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

func TestBrokerRunsJobsItKeepsApartFromPrograms(t *testing.T) {
	runDir := filepath.Join(t.TempDir(), "run", "broker")
	built, err := broker.New([]string{"PATH=" + os.Getenv("PATH")}, broker.DefaultLimits(), system.NewClock(), runDir, t.TempDir(),
		&http.Transport{}, noListeners{}, memoryBackend{items: map[string]string{}}, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	dir := t.TempDir()
	order := work.Order{Owner: "ext", Key: "k", Program: &work.Program{
		Name: "sh", Args: []string{"-c", "echo kept"}, Dir: dir, Roots: []string{dir},
	}}

	result := built.Jobs.Run(t.Context(), order, func() {})
	require.NoError(t, built.Sweeper.Sweep(t.Context()))
	require.NoError(t, built.Leftovers.Sweep(t.Context()))

	require.Equal(t, work.Done, result.Outcome, result.Reason)
	data, _, err := built.Outputs.Read("ext", "k", work.Output, 0, int(result.OutputBytes))
	require.NoError(t, err)
	require.Equal(t, "kept\n", string(data))
	require.DirExists(t, filepath.Join(filepath.Dir(runDir), "job"))
	require.DirExists(t, filepath.Join(filepath.Dir(runDir), "job-output"))
}
