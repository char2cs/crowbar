package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/environment"

	"github.com/stretchr/testify/require"
)

const textScript = "steps:\n  - do: text\n    text: hi\n"

type lineSink struct {
	mu     sync.Mutex
	buffer bytes.Buffer
	seen   chan struct{}
}

func (a *lineSink) Write(
	data []byte,
) (
	n int,
	err error,
) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err = a.buffer.Write(data)
	close(a.seen)
	return n, err
}

func (a *lineSink) bytes() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.buffer.Bytes()
}

func scriptFile(
	t *testing.T,
	body string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

type environ map[string]string

func (e environ) Lookup(
	name string,
) (
	value string,
	found bool,
) {
	value, found = e[name]
	return value, found
}

func urlOf(
	t *testing.T,
	line []byte,
) string {
	t.Helper()
	var frame struct {
		URL string `json:"url"`
	}
	require.NoError(t, json.Unmarshal(line, &frame))
	return frame.URL
}

func TestRunServeAnnouncesTheGatewayAndStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := &lineSink{seen: make(chan struct{})}
	done := make(chan int, 1)
	script := scriptFile(t, textScript)
	go func() {
		done <- Run(ctx, environment.Environment{
			Args:   []string{"gateway", "run"},
			Lookup: environ{"CROWBAR_FAKE_SCRIPT": script}.Lookup,
			Stdout: out,
			Exit:   func(int) {},
		})
	}()
	<-out.seen
	cancel()
	require.Equal(t, 0, <-done)
	require.Contains(t, urlOf(t, out.bytes()), "ws://127.0.0.1:")
}

func TestRunRefuses(t *testing.T) {
	good := scriptFile(t, textScript)
	tests := []struct {
		name string
		args []string
		env  map[string]string
	}{
		{name: "another verb", args: []string{"setup"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}},
		{name: "gateway without a verb", args: []string{"gateway"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}},
		{name: "run without a script", args: []string{"gateway", "run"}},
		{name: "run with an invalid script", args: []string{"gateway", "run"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": scriptFile(t, "steps: []\n")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, 2, refused(tc.args, tc.env))
		})
	}
}

func refused(
	args []string,
	env map[string]string,
) int {
	return Run(context.Background(), environment.Environment{Args: args, Lookup: environ(env).Lookup, Stdout: &bytes.Buffer{}, Exit: func(int) {}, Executable: "/nonexistent/hermes"})
}
