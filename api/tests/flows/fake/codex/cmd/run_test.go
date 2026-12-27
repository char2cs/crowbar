package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

const (
	echoScript    = "steps:\n  - do: echo\n    prefix: \"you said: \"\n"
	initializeRPC = "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{}}\n"
)

func TestRun(t *testing.T) {
	good := flowskit.ScriptFile(t, echoScript)
	tests := []struct {
		name       string
		args       []string
		env        map[string]string
		stdin      string
		want       int
		wantOutput string
	}{
		{name: "serves and exits clean once stdin closes", args: []string{"app-server"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}, stdin: initializeRPC, want: 0, wantOutput: "\"id\":1"},
		{name: "refuses another verb", args: []string{"exec"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}, want: 2},
		{name: "refuses no verb", env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}, want: 2},
		{name: "refuses a missing script", args: []string{"app-server"}, want: 2},
		{name: "refuses an unreadable script", args: []string{"app-server"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good + ".gone"}, want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			got := Run(context.Background(), Environment{
				Args:   tc.args,
				Lookup: flowskit.Environ(tc.env).Lookup,
				Stdin:  strings.NewReader(tc.stdin),
				Stdout: &out,
			})
			require.Equal(t, tc.want, got)
			require.Contains(t, out.String(), tc.wantOutput)
		})
	}
}

func requireHeldUntilTerminated(
	t *testing.T,
	args ...string,
) {
	t.Helper()
	ctx, terminate := context.WithCancel(context.Background())
	exited := make(chan int, 1)
	go func() {
		exited <- Run(ctx, Environment{Args: args, Lookup: flowskit.Environ{}.Lookup, Stdin: strings.NewReader("")})
	}()

	terminate()

	require.Equal(t, 0, <-exited)
}

func TestRunResumeHoldsTheNativeViewUntilTerminated(t *testing.T) {
	requireHeldUntilTerminated(t, "resume", "S1")
}

func TestRunResumeBehindAGlobalFlagHoldsTheNativeView(t *testing.T) {
	requireHeldUntilTerminated(t, "--dangerously-bypass-hook-trust", "resume", "S1", "-c", "model=\"m\"")
}

type process struct {
	stdin  *io.PipeWriter
	lines  *bufio.Scanner
	exited chan int
}

func startProcess(
	t *testing.T,
	script string,
	pid int,
) (
	p *process,
) {
	t.Helper()
	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	p = &process{stdin: inWriter, lines: bufio.NewScanner(outReader), exited: make(chan int, 1)}
	go func() {
		code := Run(context.Background(), Environment{
			Args:   []string{"app-server"},
			Lookup: flowskit.Environ{"CROWBAR_FAKE_SCRIPT": script}.Lookup,
			Stdin:  inReader,
			Stdout: outWriter,
			PID:    pid,
		})
		_ = outWriter.Close()
		p.exited <- code
	}()
	return p
}

func (p *process) send(
	t *testing.T,
	id int,
	method string,
	params string,
) {
	t.Helper()
	_, err := io.WriteString(p.stdin, fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"id\":%d,\"method\":%q,\"params\":%s}\n", id, method, params))
	require.NoError(t, err)
}

func (p *process) until(
	t *testing.T,
	marker string,
) string {
	t.Helper()
	for p.lines.Scan() {
		if strings.Contains(p.lines.Text(), marker) {
			return p.lines.Text()
		}
	}
	require.Failf(t, "marker never arrived", "%s", marker)
	return ""
}

func (p *process) stop(
	t *testing.T,
) {
	t.Helper()
	require.NoError(t, p.stdin.Close())
	for p.lines.Scan() {
	}
	require.Equal(t, 0, <-p.exited)
}

func TestRunSessionsSurviveAcrossProcesses(t *testing.T) {
	good := flowskit.ScriptFile(t, echoScript)
	first := startProcess(t, good, 1)
	first.send(t, 1, "initialize", "{}")
	first.send(t, 2, "thread/start", `{"cwd":"/work"}`)
	var started struct {
		Result struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal([]byte(first.until(t, `"id":2`)), &started))
	thread := started.Result.Thread.ID
	first.send(t, 3, "turn/start", fmt.Sprintf(`{"threadId":%q,"input":[{"type":"text","text":"hi"}]}`, thread))
	first.until(t, "turn/completed")
	first.stop(t)

	second := startProcess(t, good, 2)
	second.send(t, 1, "initialize", "{}")
	second.send(t, 4, "thread/resume", fmt.Sprintf(`{"threadId":%q}`, thread))
	resumed := second.until(t, `"id":4`)
	second.stop(t)

	require.NotContains(t, resumed, "error")
}
