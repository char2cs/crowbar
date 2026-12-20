//go:build testhooks

package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	helperHomeEnv = "CROWBAR_TEST_EXIT_HOME"
	helperSockEnv = "CROWBAR_TEST_EXIT_SOCK"
	readyPrefix   = "crowbar: ready address=unix://"
)

func TestNewHookExit_InstallsTheCommitHook(
	t *testing.T,
) {
	exit := newHookExit()
	require.NotNil(t, exit)
	assert.Len(t, commitOptions(exit), 1)
}

func TestHelperServe(
	t *testing.T,
) {
	home := os.Getenv(helperHomeEnv)
	if home == "" {
		return
	}
	ctx, stop := signal.NotifyContext(t.Context(), syscall.SIGTERM)
	defer stop()
	require.NoError(t, serve(ctx, "unix://"+os.Getenv(helperSockEnv), nil, option.WithHomeDir(home)))
}

type daemon struct {
	cmd    *exec.Cmd
	client *http.Client
}

func startDaemon(
	t *testing.T,
	home string,
) daemon {
	t.Helper()
	sock := testutil.ShortSocket(t)
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperServe$")
	cmd.Env = append(os.Environ(), helperHomeEnv+"="+home, helperSockEnv+"="+sock, "CROWBAR_HOME="+home)
	out, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	scanner := bufio.NewScanner(out)
	var hooks string
	for scanner.Scan() {
		if address, found := strings.CutPrefix(scanner.Text(), readyPrefix); found {
			hooks = address
			break
		}
	}
	require.NotEmpty(t, hooks, "daemon announced no ready line")
	go func() { _, _ = io.Copy(io.Discard, out) }()
	return daemon{cmd: cmd, client: testutil.UnixClient(t, hooks)}
}

func (d daemon) send(
	t *testing.T,
	method string,
	path string,
	body string,
) (
	status int,
	reply []byte,
	err error,
) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, "http://crowbar"+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { require.NoError(t, resp.Body.Close()) }()
	reply, err = io.ReadAll(resp.Body)
	return resp.StatusCode, reply, err
}

func (d daemon) stop(
	t *testing.T,
) {
	t.Helper()
	require.NoError(t, d.cmd.Process.Signal(syscall.SIGTERM))
	require.NoError(t, d.cmd.Wait())
}

func (d daemon) mustSend(
	t *testing.T,
	method string,
	path string,
	body string,
) []byte {
	t.Helper()
	status, reply, err := d.send(t, method, path, body)
	require.NoError(t, err)
	require.Less(t, status, http.StatusBadRequest, string(reply))
	return reply
}

func folderIDs(
	t *testing.T,
	tree []byte,
) (
	ids []string,
) {
	t.Helper()
	var envelope struct {
		Data struct {
			Folders []struct {
				ID string `json:"id"`
			} `json:"folders"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(tree, &envelope), string(tree))
	for _, folder := range envelope.Data.Folders {
		ids = append(ids, folder.ID)
	}
	return ids
}

func TestExitHook_ExitsBetweenTwoWritesAndTheRestartRecovers(
	t *testing.T,
) {
	home := filepath.Join(t.TempDir(), "home")
	require.NoError(t, os.MkdirAll(home, 0o700))
	first := startDaemon(t, home)
	var space struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(first.mustSend(t, http.MethodPost, "/v1/spaces", `{"name":"s","path":"`+t.TempDir()+`"}`), &space))
	folders := "/v1/spaces/" + space.Data.ID + "/folders"
	first.mustSend(t, http.MethodPost, folders, `{"id":"before","name":"before"}`)

	first.mustSend(t, http.MethodPost, "/testhooks/exit", `{"commit":1}`)
	_, _, err := first.send(t, http.MethodPost, folders, `{"id":"during","name":"during"}`)
	require.Error(t, err)

	var exited *exec.ExitError
	require.ErrorAs(t, first.cmd.Wait(), &exited)
	assert.Equal(t, killExitCode, exited.ExitCode())

	second := startDaemon(t, home)
	tree := second.mustSend(t, http.MethodGet, "/v1/spaces/"+space.Data.ID+"/tree", "")
	assert.Equal(t, []string{"before", "during"}, folderIDs(t, tree), string(tree))
	second.stop(t)
}

func TestArmedFromEnv(
	t *testing.T,
) {
	tests := []struct {
		name    string
		raw     string
		commits int
		exits   int
	}{
		{name: "unset never exits", raw: "", commits: 5, exits: 0},
		{name: "exits at the nth commit", raw: "3", commits: 5, exits: 1},
		{name: "first commit", raw: "1", commits: 1, exits: 1},
		{name: "garbage is ignored", raw: "soon", commits: 5, exits: 0},
		{name: "zero is ignored", raw: "0", commits: 5, exits: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.exits, exitsAfter(tc.raw, tc.commits))
		})
	}
}

func exitsAfter(
	raw string,
	commits int,
) (
	exits int,
) {
	trigger := armedFromEnv(raw, func() { exits++ })
	for range commits {
		trigger.observe("commit")
	}
	return exits
}
