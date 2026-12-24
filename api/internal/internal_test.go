package internal

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	reposetting "github.com/char2cs/crowbar/api/internal/app/repository/setting"
	usesetting "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/gateway"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	busport "github.com/char2cs/crowbar/api/internal/engine/bus/port"
	extensionspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	extensionstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	storerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

var (
	_ busport.Log                                                 = buslog.Log(nil)
	_ busport.DeadLetters                                         = buslog.Log(nil)
	_ busport.Source                                              = outbox.Outbox(nil)
	_ extensionstore.Backend[registry.Record, domainextension.ID] = adapterstore.Store[registry.Record, domainextension.ID](nil)
	_ extensionstore.Backend[registry.Book, domainextension.ID]   = adapterstore.Store[registry.Book, domainextension.ID](nil)
	_ extensionstore.Atomic[record.Revision, string]              = adapterstore.Store[record.Revision, string](nil)
	_ storerow.AtomicRows[sessionrow.Row]                         = adapterstore.Store[sessionrow.Row, string](nil)
	_ busport.Log                                                 = buslog.Log(nil)
	_ busport.DeadLetters                                         = buslog.Log(nil)
	_ busport.Source                                              = outbox.Outbox(nil)
	_ extensionspace.SettingReader                                = (*reposetting.ExtensionSettings)(nil)
	_ extensionlife.CommandSettings                               = (*reposetting.Values)(nil)
	_ usesetting.Store                                            = (*reposetting.Values)(nil)
)

func TestNew_BootsFullStack(t *testing.T) {
	dir := t.TempDir()
	c, err := New(
		context.Background(),
		"tcp://127.0.0.1:0",
		nil,
		option.WithHomeDir(dir),
	)
	require.NoError(t, err)
	t.Cleanup(c.Close)
	assert.NotNil(t, c)
	assert.Equal(t, dir, c.Home())
	assert.Nil(t, c.Halt())
}

func TestNew_ReportsTheSocketItBound(t *testing.T) {
	t.Setenv(home.EnvVar, t.TempDir()+"/x/")
	h, err := home.Resolve()
	require.NoError(t, err)

	c, err := New(context.Background(), "unix://", nil)
	require.NoError(t, err)
	t.Cleanup(c.Close)

	assert.Equal(t, "unix://"+h.Socket(), c.Address())
	assert.FileExists(t, h.Socket())
	derived, err := gateway.SocketPath("unix://")
	require.NoError(t, err)
	handed, err := gateway.SocketPath(c.Address())
	require.NoError(t, err)
	assert.Equal(t, derived, handed, "a callback handed the address dials the socket it derived before")
}

func TestNew_BindsTheSocketOfTheHomeItWasGiven(t *testing.T) {
	t.Setenv(home.EnvVar, t.TempDir())
	given := testutil.FixtureHome(t)

	c, err := New(context.Background(), "unix://", nil, option.WithHomeDir(given.Root()))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	assert.Equal(t, "unix://"+given.Socket(), c.Address())
	assert.FileExists(t, given.Socket())
}

func TestNew_ReportsItsBoundTCPAddress(t *testing.T) {
	c, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	assert.Regexp(t, `^tcp://127\.0\.0\.1:[1-9][0-9]*$`, c.Address(), "the port it bound, not the one asked")
}

func TestNew_AnExposedBindHandsCallbacksTheHomeSocket(t *testing.T) {
	for _, host := range []string{"tcp://0.0.0.0:0", "tcp://[::]:0"} {
		t.Run(host, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			c, err := New(context.Background(), host, nil, option.WithHomeDir(h.Root()))
			require.NoError(t, err)
			t.Cleanup(c.Close)

			assert.Equal(t, "unix://"+h.Socket(), c.Address())
		})
	}
}

func TestNew_InvalidHost_ReturnsError(t *testing.T) {
	_, err := New(context.Background(), "bogus://x", nil, option.WithHomeDir(t.TempDir()))
	assert.Error(t, err)
}

func TestNew_InvalidHomeDir_ReturnsError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))

	_, err := New(
		context.Background(),
		"tcp://127.0.0.1:0",
		nil,
		option.WithHomeDir(filepath.Join(file, "home")),
	)
	assert.ErrorContains(t, err, "internal: migrate: migration: begin: migrate: create home")
}

func TestNew_RefusesASecondDaemonOnTheSameHome(t *testing.T) {
	h := testutil.FixtureHome(t)
	_, err := bootDaemon(t.Context(), t, h)
	require.NoError(t, err)
	sock := testutil.ShortSocket(t)

	_, err = New(t.Context(), "unix://"+sock, nil, option.WithHomeDir(h.Root()))

	require.ErrorIs(t, err, migrate.ErrHomeLocked)
	assert.NoFileExists(t, sock)
}

func olderHome(
	t *testing.T,
) home.Home {
	t.Helper()
	h := testutil.FixtureHome(t)
	require.NoError(t, os.MkdirAll(h.State(), 0o700))
	return h
}

func TestNew_RunsThePreOpenStepsBeforeServing(t *testing.T) {
	h := olderHome(t)

	d, err := bootDaemon(t.Context(), t, h)
	require.NoError(t, err)

	applied := migratetest.Applied(t, h)
	for _, number := range []int{6, 9, 10, 11, 21} {
		assert.Len(t, applied[number], 1, "step %d", number)
	}
	health := d.get(t, "/v1/health")
	assert.Equal(t, http.StatusOK, health.status)
	assert.Equal(t, "ok", health.Data.Status, health.raw)
}

func TestNew_HaltsOnANewerLayout(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	warnings := testutil.CaptureLog(t, testutil.AtLeast(slog.LevelWarn))

	d, err := bootDaemon(t.Context(), t, h)
	require.NoError(t, err)

	assert.Empty(t, warnings, "a clean halt warns of nothing: serve announces it")

	health := d.get(t, "/v1/health")
	require.Equal(t, http.StatusOK, health.status)
	assert.Equal(t, "halted", health.Data.Status)
	halt := detail[migratehalt.Halt](t, health)
	assert.Equal(t, migratehalt.LayoutNewer, halt.Reason)
	assert.Equal(t, *d.Halt(), halt)
	projects := d.get(t, "/v1/spaces")
	assert.Equal(t, http.StatusServiceUnavailable, projects.status)
	assert.Equal(t, "daemon_halted", projects.Code)
	assert.Equal(t, halt.Message, projects.Error)
	page := call(t, d.client, http.MethodGet, "/", http.Header{"Accept": {"text/html"}})
	assert.Contains(t, page.raw, "Crowbar could not start.")
	assert.Contains(t, page.raw, "Fix the cause above and restart Crowbar.", "a halt never ends by itself")
	_, err = hookurl.Read(h.Root())
	require.Error(t, err, "a halted daemon serves no hooks")
	assert.NoDirExists(t, h.MigrateDir())
	assert.Equal(t, []string{"LAYOUT 2", "state/.lock 0"}, testutil.TreeSnapshot(t, h))
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	assert.NoError(t, d.Run(cancelled))
}

func TestNew_AHaltedDaemonAnswersTheWebview(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	d, err := bootDaemon(t.Context(), t, h)
	require.NoError(t, err)
	webview := http.Header{"Origin": {"tauri://localhost"}}

	health := call(t, d.client, http.MethodGet, "/v1/health", webview)
	refused := call(t, d.client, http.MethodPost, "/v1/spaces", webview)
	preflight := call(t, d.client, http.MethodOptions, "/v1/spaces",
		http.Header{"Origin": {"tauri://localhost"}, "Access-Control-Request-Method": {"POST"}})

	assert.Equal(t, http.StatusOK, health.status)
	assert.Equal(t, "tauri://localhost", health.header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, http.StatusServiceUnavailable, refused.status)
	assert.Equal(t, "tauri://localhost", refused.header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, http.StatusNoContent, preflight.status)
	assert.Equal(t, "tauri://localhost", preflight.header.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, preflight.header.Get("Access-Control-Allow-Methods"), "POST")
}

func TestNew_AMigratingDaemonShowsABrowserAPageThatReloads(t *testing.T) {
	h := olderHome(t)
	sock := testutil.ShortSocket(t)
	client := testutil.UnixClient(t, sock)
	type ask struct{ method, path, accept string }
	asks := map[string]ask{
		"browser":        {http.MethodGet, "/", "text/html,application/xhtml+xml,*/*;q=0.8"},
		"json":           {http.MethodGet, "/", "application/json"},
		"json first":     {http.MethodGet, "/", "application/json, text/html;q=0.1"},
		"anything":       {http.MethodGet, "/", "*/*"},
		"no accept":      {http.MethodGet, "/", ""},
		"head":           {http.MethodHead, "/", "text/html"},
		"api path, html": {http.MethodGet, "/v1/spaces", "text/html"},
	}
	got := map[string]answer{}
	midway := slog.New(testutil.OnLog("migrate: step started", func(slog.Record) {
		if len(got) > 0 {
			return
		}
		for name, a := range asks {
			got[name] = call(t, client, a.method, a.path, http.Header{"Accept": {a.accept}})
		}
	}))

	c, err := New(t.Context(), "unix://"+sock, nil, option.WithHomeDir(h.Root()), withMigrateLog(midway))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	require.NotEmpty(t, got, "no step ran")
	page := got["browser"]
	assert.Equal(t, http.StatusServiceUnavailable, page.status)
	assert.True(t, strings.HasPrefix(page.header.Get("Content-Type"), "text/html"), page.header)
	assert.Contains(t, page.raw, "this page reloads by itself")
	assert.Contains(t, page.raw, `fetch("/v1/health")`)
	assert.Contains(t, page.raw, "location.reload()")
	for _, name := range []string{"json", "json first", "anything", "no accept", "api path, html"} {
		assert.Equal(t, "daemon_migrating", got[name].Code, "%s is never the page: %s", name, got[name].raw)
	}
	assert.Equal(t, "application/json", got["head"].header.Get("Content-Type"), "only a GET opens the page")
}

func TestNew_HaltsWhenAPlanFails(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/store/agent_activity.db", "not a database")
	warnings := testutil.CaptureLog(t, testutil.AtLeast(slog.LevelWarn))

	d, err := bootDaemon(t.Context(), t, h)
	require.NoError(t, err)

	assert.Empty(t, warnings, "a clean halt warns of nothing: serve announces it")

	health := d.get(t, "/v1/health")
	assert.Equal(t, "halted", health.Data.Status)
	halt := detail[migratehalt.Halt](t, health)
	assert.Equal(t, migratehalt.PlanFailed, halt.Reason)
	require.NotNil(t, halt.Step)
	assert.Equal(t, "chat-ledger", halt.Step.Name)
	sess, err := migration.Begin(t.Context(), h, migrateapply.Options{})
	if sess != nil {
		require.NoError(t, sess.Close())
	}
	require.ErrorIs(t, err, migrate.ErrHomeLocked, "the halted daemon still holds the home")
}

func TestNew_HaltsOnAHomeItCannotPutInOrder(t *testing.T) {
	partial := filepath.Join("migrate", "backups", "20261017T010203.000000000Z.partial")
	tests := map[string]struct{ file, content, locked string }{
		"a half-written backup that cannot be removed": {
			file: filepath.Join(partial, "state", "x"), content: "x", locked: filepath.Join(partial, "state"),
		},
		"a run left open in a ledger that cannot be written": {
			file:    filepath.Join("migrate", "ledger.jsonl"),
			content: `{"v":1,"kind":"run.start","run":"r-killed","pending":[1]}` + "\n",
			locked:  filepath.Join("migrate", "ledger.jsonl"),
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assertHaltsHoldingHome(t, tc.file, tc.content, tc.locked)
		})
	}
}

func assertHaltsHoldingHome(
	t *testing.T,
	file string,
	content string,
	lockedRel string,
) {
	t.Helper()
	testutil.RequirePermissionEnforcement(t)
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, file, content)
	locked := filepath.Join(h.Root(), lockedRel)
	require.NoError(t, os.Chmod(locked, 0o500))
	t.Cleanup(chmodBack(t, locked))

	d, err := bootDaemon(t.Context(), t, h)

	require.NoError(t, err)
	health := d.get(t, "/v1/health")
	assert.Equal(t, "halted", health.Data.Status, health.raw)
	assert.Equal(t, migratehalt.IOFailed, detail[migratehalt.Halt](t, health).Reason)
	assertHomeStillLocked(t, h)
}

func chmodBack(
	t *testing.T,
	path string,
) func() {
	t.Helper()
	return func() {
		require.NoError(t, os.Chmod(path, 0o700))
	}
}

func assertHomeStillLocked(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	sess, err := migration.Begin(t.Context(), h, migrateapply.Options{})
	if sess != nil {
		require.NoError(t, sess.Close())
	}
	require.ErrorIs(t, err, migrate.ErrHomeLocked, "the halted daemon still holds the home")
}

func TestNew_HaltsOnAHomeItCannotLock(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state", "a file, not a directory")

	d, err := bootDaemon(t.Context(), t, h)

	require.NoError(t, err)
	health := d.get(t, "/v1/health")
	assert.Equal(t, "halted", health.Data.Status, health.raw)
	halt := detail[migratehalt.Halt](t, health)
	assert.Equal(t, migratehalt.IOFailed, halt.Reason)
	assert.Contains(t, halt.Message, "create state directory")
	assert.Equal(t, http.StatusServiceUnavailable, d.get(t, "/v1/spaces").status)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	assert.NoError(t, d.Run(cancelled))
	require.NoError(t, os.Remove(filepath.Join(h.Root(), "state")))
	sess, err := migration.Begin(t.Context(), h, migrateapply.Options{})
	require.NoError(t, err, "the halted daemon holds no lock")
	require.NoError(t, sess.Close())
}

func TestNew_CancelledDuringMigrationReturnsTheContextError(t *testing.T) {
	h := olderHome(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	sock := testutil.ShortSocket(t)

	c, err := New(ctx, "unix://"+sock, nil, option.WithHomeDir(h.Root()))

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, c)
	records := readLedger(t, h)
	assert.Equal(t, ledgerRecord{Kind: "run.end", Outcome: "interrupted"}, records[len(records)-1])
	assert.NoFileExists(t, sock)
	requireHomeFree(t, h)
}

func TestNew_CancelledDuringAStepStopsWhatItStarted(t *testing.T) {
	h := olderHome(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancelPostOpen := slog.New(testutil.OnLog("migrate: step started", func(r slog.Record) {
		cancel()
	}))
	var err error

	pprof.Do(ctx, pprof.Labels("internal_new", t.Name()), func(ctx context.Context) {
		_, err = New(ctx, "unix://"+testutil.ShortSocket(t), nil,
			option.WithHomeDir(h.Root()), withMigrateLog(cancelPostOpen))
	})

	require.ErrorIs(t, err, context.Canceled)
	assert.NotContains(t, err.Error(), "\n", "the teardown failed nothing")
	records := readLedger(t, h)
	assert.Equal(t, ledgerRecord{Kind: "run.end", Outcome: "interrupted"}, records[len(records)-1])
	requireHomeFree(t, h)
	assert.Eventually(t, func() bool { return !labelled(t, "internal_new", t.Name()) },
		5*time.Second, 10*time.Millisecond, "goroutines New started outlived it")
}

func TestNew_DefaultDirs_UsesHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv(home.EnvVar, "")
	c, err := New(
		context.Background(),
		"tcp://127.0.0.1:0",
		nil,
	)
	require.NoError(t, err)
	t.Cleanup(c.Close)
	assert.NotNil(t, c)
}

func writeFileInPlaceOfDir(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, nil, 0o600))
}

func writeCorruptIdentity(
	t *testing.T,
	tlsDir string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(tlsDir, 0o700))
	for _, name := range []string{"cert.pem", "key.pem"} {
		require.NoError(t, os.WriteFile(filepath.Join(tlsDir, name), []byte("not a pem"), 0o600))
	}
}

func bindFor(
	t *testing.T,
	host string,
) string {
	t.Helper()
	if host == "unix" {
		return "unix://" + testutil.ShortSocket(t)
	}
	return host
}

func startLocalDaemon(
	t *testing.T,
	host string,
	h home.Home,
) {
	t.Helper()
	c, err := New(context.Background(), bindFor(t, host), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	t.Cleanup(c.Close)
}

func TestRegression_New_LocalDaemonNeverTouchesTheTLSDir(t *testing.T) {
	tests := map[string]struct {
		host  string
		spoil func(t *testing.T, tlsDir string)
	}{
		"unix not a dir": {host: "unix", spoil: writeFileInPlaceOfDir},
		"unix corrupt":   {host: "unix", spoil: writeCorruptIdentity},
		"tcp not a dir":  {host: "tcp://127.0.0.1:0", spoil: writeFileInPlaceOfDir},
		"tcp corrupt":    {host: "tcp://127.0.0.1:0", spoil: writeCorruptIdentity},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			tc.spoil(t, filepath.Join(h.Root(), "tls"))

			startLocalDaemon(t, tc.host, h)
		})
	}
}

func TestRegression_New_LocalDaemonCreatesNoTLSIdentity(t *testing.T) {
	for _, host := range []string{"unix", "tcp://127.0.0.1:0"} {
		t.Run(host, func(t *testing.T) {
			h := testutil.FixtureHome(t)

			startLocalDaemon(t, host, h)

			_, err := os.Stat(filepath.Join(h.Root(), "tls"))
			assert.ErrorIs(t, err, fs.ErrNotExist, "a local daemon must not create a TLS identity")
		})
	}
}

func TestRegression_New_ExposedBindRefusesAnUnloadableIdentity(t *testing.T) {
	h := testutil.FixtureHome(t)
	tlsDir := filepath.Join(h.Root(), "tls")
	writeCorruptIdentity(t, tlsDir)

	_, err := New(context.Background(), "tcp://localhost.:0", nil, option.WithHomeDir(h.Root()))

	require.ErrorContains(t, err, "identity cannot be loaded")
	require.ErrorContains(t, err, "identity change")
	cert, readErr := os.ReadFile(filepath.Join(tlsDir, "cert.pem"))
	require.NoError(t, readErr)
	assert.Equal(t, "not a pem", string(cert), "the corrupt identity must be left for the operator, not regenerated")
}

type daemon struct {
	*Container
	client *http.Client
}

func bootDaemon(
	ctx context.Context,
	t *testing.T,
	h home.Home,
) (
	d daemon,
	err error,
) {
	t.Helper()
	sock := testutil.ShortSocket(t)
	c, err := New(ctx, "unix://"+sock, nil, option.WithHomeDir(h.Root()))
	if c != nil {
		t.Cleanup(c.Close)
	}
	return daemon{Container: c, client: testutil.UnixClient(t, sock)}, err
}

type envelope struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    string `json:"code"`
	Data    struct {
		Status string          `json:"status"`
		PID    int             `json:"pid"`
		Detail json.RawMessage `json:"detail"`
	} `json:"data"`
}

type answer struct {
	status int
	header http.Header
	raw    string
	envelope
}

func call(
	t *testing.T,
	client *http.Client,
	method string,
	path string,
	header http.Header,
) (
	a answer,
) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, "http://crowbar"+path, http.NoBody)
	require.NoError(t, err)
	for k, v := range header {
		req.Header[k] = v
	}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { require.NoError(t, resp.Body.Close()) }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	a = answer{status: resp.StatusCode, header: resp.Header, raw: string(raw)}
	if len(raw) > 0 && strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		require.NoError(t, json.Unmarshal(raw, &a.envelope), string(raw))
	}
	return a
}

func (d daemon) get(
	t *testing.T,
	path string,
) (
	a answer,
) {
	t.Helper()
	return call(t, d.client, http.MethodGet, path, nil)
}

func detail[T any](
	t *testing.T,
	a answer,
) (
	out T,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal(a.Data.Detail, &out), a.raw)
	return out
}

type ledgerRecord struct {
	Kind    string `json:"kind"`
	Step    int    `json:"step,omitempty"`
	Name    string `json:"name,omitempty"`
	Outcome string `json:"outcome,omitempty"`
}

func readLedger(
	t *testing.T,
	h home.Home,
) (
	out []ledgerRecord,
) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(h.MigrateDir(), "ledger.jsonl"))
	require.NoError(t, err)
	lines := bufio.NewScanner(bytes.NewReader(raw))
	for lines.Scan() {
		var r ledgerRecord
		require.NoError(t, json.Unmarshal(lines.Bytes(), &r))
		out = append(out, r)
	}
	require.NoError(t, lines.Err())
	return out
}

func requireHomeFree(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	sess, err := migration.Begin(t.Context(), h, migrateapply.Options{})
	require.NoError(t, err, "the home is free")
	require.NoError(t, sess.Close())
}

func labelled(
	t *testing.T,
	key string,
	value string,
) bool {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, pprof.Lookup("goroutine").WriteTo(&buf, 1))
	return strings.Contains(buf.String(), fmt.Sprintf("%q:%q", key, value))
}

type device struct {
	t     *testing.T
	local *http.Client
	tls   *http.Client
	port  string
}

func (d *device) do(
	client *http.Client,
	base string,
	method string,
	path string,
	bearer string,
	body string,
) (
	status int,
	raw []byte,
) {
	d.t.Helper()
	req, err := http.NewRequestWithContext(d.t.Context(), method, base+path, strings.NewReader(body))
	require.NoError(d.t, err)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err = io.ReadAll(resp.Body)
	require.NoError(d.t, err)
	return resp.StatusCode, raw
}

func (d *device) local200(
	method string,
	path string,
	body string,
	out any,
) {
	d.t.Helper()
	code, raw := d.do(d.local, "http://daemon", method, path, "", body)
	require.Equal(d.t, http.StatusOK, code, string(raw))
	d.decode(raw, out)
}

func (d *device) remote(
	method string,
	path string,
	bearer string,
	body string,
) (
	int,
	[]byte,
) {
	d.t.Helper()
	d.tls.CloseIdleConnections()
	return d.do(d.tls, "https://127.0.0.1:"+d.port, method, path, bearer, body)
}

func (d *device) dial() (
	*tls.Conn,
	error,
) {
	conn, err := (&tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true}}).DialContext(d.t.Context(), "tcp", "127.0.0.1:"+d.port)
	if err != nil {
		return nil, err
	}
	tlsConn, ok := conn.(*tls.Conn)
	require.True(d.t, ok)
	return tlsConn, nil
}

func (d *device) decode(
	raw []byte,
	out any,
) {
	d.t.Helper()
	if out == nil {
		return
	}
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	require.NoError(d.t, json.Unmarshal(raw, &env), string(raw))
	require.NoError(d.t, json.Unmarshal(env.Data, out), string(raw))
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()
	_, port, err := net.SplitHostPort(ln.Addr().String())
	require.NoError(t, err)
	return port
}

type accessBody struct {
	Enabled     bool   `json:"enabled"`
	Fingerprint string `json:"fingerprint"`
}

func withMigrateLog(
	l *slog.Logger,
) option.Option {
	return func(c *option.Config) {
		c.MigrateLog = l
	}
}

func TestReport_IsStartingUntilTheSessionIsPublished(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	sock := testutil.ShortSocket(t)
	client := testutil.UnixClient(t, sock)
	var health, refusal answer
	askBeforePublish := slog.New(testutil.OnLog("migrate: halted", func(slog.Record) {
		health = call(t, client, http.MethodGet, "/v1/health", nil)
		refusal = call(t, client, http.MethodGet, "/v1/spaces", nil)
	}))

	c, err := New(t.Context(), "unix://"+sock, nil,
		option.WithHomeDir(h.Root()), withMigrateLog(askBeforePublish))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	assert.Equal(t, http.StatusOK, health.status)
	assert.Equal(t, "migrating", health.Data.Status, health.raw)
	assert.Equal(t, "null", string(health.Data.Detail), health.raw)
	assert.Equal(t, http.StatusServiceUnavailable, refusal.status)
	assert.Equal(t, "daemon_migrating", refusal.Code)
	assert.Equal(t, "Crowbar is starting", refusal.Error)
}

type progress struct {
	Phase string  `json:"phase"`
	Step  step.ID `json:"step"`
	Index int     `json:"index"`
	Total int     `json:"total"`
}

func TestReport_NamesTheStepThatIsRunning(t *testing.T) {
	h := olderHome(t)
	sock := testutil.ShortSocket(t)
	client := testutil.UnixClient(t, sock)
	var healths, refusals []answer
	askAtEachStep := slog.New(testutil.OnLog("migrate: step started", func(slog.Record) {
		healths = append(healths, call(t, client, http.MethodGet, "/v1/health", nil))
		refusals = append(refusals, call(t, client, http.MethodGet, "/v1/spaces", nil))
	}))

	c, err := New(t.Context(), "unix://"+sock, nil,
		option.WithHomeDir(h.Root()), withMigrateLog(askAtEachStep))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	require.Len(t, healths, 12)
	for _, health := range healths {
		assert.Equal(t, http.StatusOK, health.status)
		assert.Equal(t, "migrating", health.Data.Status, health.raw)
	}
	assert.Equal(t, progress{Phase: "pre-open", Step: step.ID{Number: 9, Name: "ledger-layout"}, Index: 1, Total: 12},
		detail[progress](t, healths[0]))
	assert.Equal(t, progress{Phase: "pre-open", Step: step.ID{Number: 6, Name: "chat-ledger"}, Index: 2, Total: 12},
		detail[progress](t, healths[1]))
	assert.Equal(t, http.StatusServiceUnavailable, refusals[0].status)
	assert.Equal(t, "daemon_migrating", refusals[0].Code)
	assert.Equal(t, "Crowbar is upgrading its data (step 1 of 12: ledger-layout)", refusals[0].Error)
	assert.Equal(t, "Crowbar is upgrading its data (step 2 of 12: chat-ledger)", refusals[1].Error)
	assert.Equal(t, "Crowbar is upgrading its data (step 12 of 12: drop)", refusals[11].Error)
}

func TestBootReport_RefusalCodesAreProblemCodes(t *testing.T) {
	assert.Equal(t, "daemon_"+string(bootgate.StateMigrating), string(problem.DaemonMigrating))
	assert.Equal(t, "daemon_"+string(bootgate.StateHalted), string(problem.DaemonHalted))
	assert.Equal(t, http.StatusServiceUnavailable, problem.DaemonMigrating.Status())
}

const sampleManifest = `manifest: 1
id: sample
name: Sample
version: %s
author: Tester
description: A sample extension.
world: crowbar:extension/extension@1.0.0
wasm: extension.wasm
files:
  extension.wasm: %s
%s`

const (
	sampleBefore = `grants:
  - net: [example.org]
contributes:
  decorations: [row.badges]
  settings:
    - { key: sample.gone, section: Sample, title: Gone, type: string, default: old, scope: global }
    - { key: sample.compact, section: Sample, title: Compact, type: boolean, default: false, scope: global }
`
	sampleAfter = `grants:
  - net: [example.org, other.org]
contributes:
  decorations: [row.badges, thread-header.chips]
  settings:
    - { key: sample.compact, section: Sample, title: Compact, type: string, default: roomy, scope: global }
`
)

func samplePackage(
	t *testing.T,
	version string,
	declares string,
) (
	path string,
) {
	t.Helper()
	wasm := []byte("\x00asm\x0d\x00\x01\x00")
	sum := sha256.Sum256(wasm)
	manifest := fmt.Sprintf(sampleManifest, version, hex.EncodeToString(sum[:]), declares)
	path = filepath.Join(t.TempDir(), "sample-"+version+".crowbar-ext")
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range map[string][]byte{"extension.wasm": wasm, "crowbar.extension.yaml": []byte(manifest)} {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0o600))
	return path
}

type daemonClient struct {
	base string
}

func (d daemonClient) call(
	t *testing.T,
	method string,
	path string,
	body string,
) (
	decoded map[string]any,
) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, d.base+path, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { require.NoError(t, response.Body.Close()) }()
	require.NoError(t, json.NewDecoder(response.Body).Decode(&decoded))
	require.Less(t, response.StatusCode, http.StatusBadRequest, decoded)
	return decoded
}

func (d daemonClient) install(
	t *testing.T,
	path string,
) string {
	t.Helper()
	encoded, err := json.Marshal(map[string]string{"path": path})
	require.NoError(t, err)
	answer := d.call(t, http.MethodPost, "/v1/extensions", string(encoded))
	view, ok := answer["data"].(map[string]any)
	require.True(t, ok, answer)
	return fmt.Sprint(view["outcome"])
}

func (d daemonClient) listed(
	t *testing.T,
) map[string]any {
	t.Helper()
	answer := d.call(t, http.MethodGet, "/v1/extensions", "")
	body, ok := answer["data"].(map[string]any)
	require.True(t, ok, answer)
	return namedIn(t, body["extensions"], "id", "sample")
}

func (d daemonClient) settings(
	t *testing.T,
) any {
	t.Helper()
	return d.call(t, http.MethodGet, "/v1/settings", "")["data"]
}

func namedIn(
	t *testing.T,
	list any,
	field string,
	value string,
) map[string]any {
	t.Helper()
	items, ok := list.([]any)
	require.True(t, ok, list)
	for _, item := range items {
		held, isObject := item.(map[string]any)
		if isObject && held[field] == value {
			return held
		}
	}
	return nil
}

func TestNew_AnUpdateIsReviewedAcceptedAndRetiresItsSettings(t *testing.T) {
	c, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(c.Close)
	daemon := daemonClient{base: "http://" + strings.TrimPrefix(c.Address(), "tcp://")}

	require.Equal(t, "installed", daemon.install(t, samplePackage(t, "1.0.0", sampleBefore)))
	daemon.call(t, http.MethodPut, "/v1/settings/sample.gone", `{"value":"kept"}`)
	daemon.call(t, http.MethodPut, "/v1/settings/sample.compact", `{"value":true}`)
	require.Equal(t, "awaiting-review", daemon.install(t, samplePackage(t, "2.0.0", sampleAfter)))

	assert.Equal(t, map[string]any{
		"version": "2.0.0",
		"adds":    []any{map[string]any{"kind": "decoration", "title": "thread-header.chips"}},
		"grants":  []any{"net:other.org"},
	}, daemon.listed(t)["staged"])

	daemon.call(t, http.MethodPost, "/v1/extensions/sample/accept", "")

	accepted := daemon.listed(t)
	assert.Equal(t, "2.0.0", accepted["version"])
	assert.NotContains(t, accepted, "staged")
	assert.Equal(t, "disabled", accepted["desired"])
	assert.Nil(t, namedIn(t, daemon.settings(t), "key", "sample.gone"))
	compact := namedIn(t, daemon.settings(t), "key", "sample.compact")
	assert.Equal(t, "roomy", compact["value"])
	assert.Equal(t, true, compact["reset"])
}

func TestNew_AnEnabledExtensionIsServedAgainAfterARestart(t *testing.T) {
	dir := t.TempDir()
	first, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(dir))
	require.NoError(t, err)
	daemon := daemonClient{base: "http://" + strings.TrimPrefix(first.Address(), "tcp://")}
	require.Equal(t, "installed", daemon.install(t, samplePackage(t, "1.0.0", sampleBefore)))
	daemon.call(t, http.MethodPost, "/v1/extensions/sample/enable", "")
	before := daemon.listed(t)
	first.Close()
	second, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(dir))
	require.NoError(t, err)
	t.Cleanup(second.Close)
	daemon = daemonClient{base: "http://" + strings.TrimPrefix(second.Address(), "tcp://")}
	assert.Equal(t, before, daemon.listed(t))
}

func TestNew_ListsTheTerminalsOfTheLastRunUnderTheirIDs(t *testing.T) {
	dir := t.TempDir()
	first := startedOn(t, dir)
	space := posted(t, first, "/v1/spaces", `{"name":"Demo","path":"`+t.TempDir()+`"}`, "id")
	thread := "6c9f2f0e-7d0b-4d6c-9a57-0c9f2f7a1b11"
	posted(t, first, "/v1/spaces/"+space+"/threads", `{"id":"`+thread+`","surface":"chat"}`, "")
	inSpace := posted(t, first, "/v1/spaces/"+space+"/terminals", `{}`, "sessionId")
	inThread := posted(t, first, "/v1/threads/"+thread+"/terminals", `{}`, "sessionId")
	first.Close()

	second := startedOn(t, dir)
	t.Cleanup(second.Close)

	assert.Contains(t, fetched(t, second, "/v1/spaces/"+space+"/terminals"), inSpace)
	assert.Contains(t, fetched(t, second, "/v1/threads/"+thread+"/terminals"), inThread)
}

func startedOn(
	t *testing.T,
	dir string,
) (
	c *Container,
) {
	t.Helper()
	c, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(dir))
	require.NoError(t, err)
	return c
}

func posted(
	t *testing.T,
	c *Container,
	path string,
	body string,
	field string,
) (
	value string,
) {
	t.Helper()
	res := answered(t, c, http.MethodPost, path, body)
	defer func() { require.NoError(t, res.Body.Close()) }()
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Less(t, res.StatusCode, http.StatusMultipleChoices, string(raw))
	var envelope struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &envelope))
	value, _ = envelope.Data[field].(string)
	return value
}

func fetched(
	t *testing.T,
	c *Container,
	path string,
) (
	body string,
) {
	t.Helper()
	res := answered(t, c, http.MethodGet, path, "")
	defer func() { require.NoError(t, res.Body.Close()) }()
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return string(raw)
}

func answered(
	t *testing.T,
	c *Container,
	method string,
	path string,
	body string,
) (
	res *http.Response,
) {
	t.Helper()
	url := "http://" + strings.TrimPrefix(c.Address(), "tcp://") + path
	request, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(request)
	require.NoError(t, err)
	return res
}
