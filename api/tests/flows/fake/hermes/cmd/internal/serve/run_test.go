package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"sync"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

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
	script := flowskit.ScriptFile(t, textScript)
	go func() {
		done <- Run(ctx, environment.Environment{
			Args:   []string{"gateway", "run"},
			Lookup: flowskit.Environ{"CROWBAR_FAKE_SCRIPT": script}.Lookup,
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
	good := flowskit.ScriptFile(t, textScript)
	tests := []struct {
		name string
		args []string
		env  map[string]string
	}{
		{name: "another verb", args: []string{"setup"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}},
		{name: "gateway without a verb", args: []string{"gateway"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}},
		{name: "run without a script", args: []string{"gateway", "run"}},
		{name: "run with an invalid script", args: []string{"gateway", "run"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": flowskit.ScriptFile(t, "steps: []\n")}},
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
	return Run(context.Background(), environment.Environment{Args: args, Lookup: flowskit.Environ(env).Lookup, Stdout: &bytes.Buffer{}, Exit: func(int) {}, Executable: "/nonexistent/hermes"})
}
