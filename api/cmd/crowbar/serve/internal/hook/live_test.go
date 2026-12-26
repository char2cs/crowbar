//go:build testhooks

package hook

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	helperHomeEnv = "CROWBAR_TEST_EXIT_HOME"
	helperSockEnv = "CROWBAR_TEST_EXIT_SOCK"
	readyPrefix   = "crowbar: ready address=unix://"
)

func TestHelperServe(
	t *testing.T,
) {
	home := os.Getenv(helperHomeEnv)
	if home == "" {
		return
	}
	ctx, stop := signal.NotifyContext(t.Context(), syscall.SIGTERM)
	defer stop()
	hooks := New()
	container, err := internal.New(ctx, "unix://"+os.Getenv(helperSockEnv), nil, append(hooks.Options(), option.WithHomeDir(home))...)
	require.NoError(t, err)
	defer container.Close()
	require.NoError(t, hooks.AnnounceReady(ctx, os.Stdout, container.Address()))
	require.NoError(t, container.Run(ctx))
}

func TestNew_InstallsEveryHook(
	t *testing.T,
) {
	assert.Len(t, New().Options(), 5)
}

func TestAnnounceReady(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	socket := filepath.Join(t.TempDir(), "e.sock")
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{name: "unix socket is announced behind the fault proxy", address: "unix://" + socket, want: "crowbar: ready address=unix://" + frontOf(socket) + "\n"},
		{name: "tcp is announced as is", address: "tcp://127.0.0.1:3737", want: "crowbar: ready address=tcp://127.0.0.1:3737\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, New().AnnounceReady(t.Context(), &out, tt.address))
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func frontOf(
	socket string,
) string {
	return strings.TrimSuffix(socket, ".sock") + ".hook"
}

func TestAnnounceReady_FitsWhereverTheEngineSocketFits(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	longest := map[bool]int{true: 107, false: 103}[runtime.GOOS == "linux"]
	dir := filepath.Dir(testutil.ShortSocket(t))
	padding := longest - len(filepath.Join(dir, "e.sock"))
	socket := filepath.Join(dir, strings.Repeat("e", padding+1)+".sock")
	require.Len(t, socket, longest)

	require.NoError(t, New().AnnounceReady(t.Context(), io.Discard, "unix://"+socket))
}

func TestAnnounceReady_UnbindableSocket(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	var out bytes.Buffer
	require.Error(t, New().AnnounceReady(t.Context(), &out, "unix://"+filepath.Join(t.TempDir(), "absent", "e.sock")))
	assert.Empty(t, out.String())
}

func TestAnnounceReady_AfterKilledEngine(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	socket := filepath.Join(t.TempDir(), "e.sock")
	leftover, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", frontOf(socket))
	require.NoError(t, err)
	unix, ok := leftover.(*net.UnixListener)
	require.True(t, ok)
	unix.SetUnlinkOnClose(false)
	require.NoError(t, leftover.Close())
	var out bytes.Buffer
	require.NoError(t, New().AnnounceReady(t.Context(), &out, "unix://"+socket))
	assert.Equal(t, "crowbar: ready address=unix://"+frontOf(socket)+"\n", out.String())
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
	assert.Equal(t, 137, exited.ExitCode())

	second := startDaemon(t, home)
	tree := second.mustSend(t, http.MethodGet, "/v1/spaces/"+space.Data.ID+"/tree", "")
	assert.Equal(t, []string{"before", "during"}, folderIDs(t, tree), string(tree))
	second.stop(t)
}
