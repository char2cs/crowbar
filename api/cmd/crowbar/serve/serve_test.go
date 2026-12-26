package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestServe_AFailedStartPrintsTheErrorWithoutUsage(t *testing.T) {
	t.Setenv("PATH", os.Getenv("PATH"))
	root := &cobra.Command{Use: "crowbar"}
	root.AddCommand(Command(noAssets))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"serve", "--host", "bogus://x"})

	err := root.Execute()

	require.Error(t, err)
	assert.Contains(t, out.String(), "failed to start")
	assert.NotContains(t, out.String(), "Usage:")
}

func healthStatus(
	t *testing.T,
	sock string,
) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://crowbar/v1/health", http.NoBody)
	require.NoError(t, err)
	resp, err := testutil.UnixClient(t, sock).Do(req)
	require.NoError(t, err)
	defer func() { require.NoError(t, resp.Body.Close()) }()
	var health struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&health))
	return health.Data.Status
}

func TestServe_ACancelledBootExitsCleanly(t *testing.T) {
	h := testutil.FixtureHome(t)
	require.NoError(t, os.MkdirAll(h.State(), 0o700))
	interrupted := testutil.CaptureLog(t, testutil.Message("daemon: boot interrupted"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := run(ctx, "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))

	require.NoError(t, err)
	var record slog.Record
	select {
	case record = <-interrupted:
	default:
		t.Fatal("serve said nothing of the boot it gave up")
	}
	logged, ok := testutil.Attrs(record)["err"].Any().(error)
	require.True(t, ok, "the record carries New's error")
	require.ErrorIs(t, logged, context.Canceled)
	assert.Contains(t, logged.Error(), "internal: migrate: ")
}

func TestServe_AHaltedDaemonLogsWhyAndServesUntilStopped(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	errorLines := testutil.CaptureLog(t, testutil.AtLeast(slog.LevelError))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	sock := testutil.ShortSocket(t)
	done := make(chan error, 1)

	go func() { done <- run(ctx, "unix://"+sock, nil, option.WithHomeDir(h.Root())) }()
	var record slog.Record
	select {
	case record = <-errorLines:
	case err := <-done:
		t.Fatalf("serve returned before it logged the halt: %v", err)
	}
	status := healthStatus(t, sock)
	select {
	case err := <-done:
		t.Fatalf("serve returned before it was stopped: %v", err)
	default:
	}
	cancel()

	require.NoError(t, <-done)
	assert.Equal(t, "halted", status)
	assert.Equal(t, "daemon: halted", record.Message, "the first error line names the halt")
	assert.Empty(t, errorLines, "one halt, one error line")
	attrs := testutil.Attrs(record)
	assert.Equal(t, slog.LevelError, record.Level)
	assert.Equal(t, "layout_newer", attrs["reason"].String())
	assert.Contains(t, attrs["message"].String(), "this home is at layout 9")
}

func noAssets() (
	fs.FS,
	error,
) {
	return nil, nil
}
