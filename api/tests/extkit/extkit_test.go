package extkit_test

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	fakeSocketName = "crowbar.sock"
	fakeBadPackage = "bad.crowbar-ext"
	fakeBadCode    = 10
	testWindow     = 20 * time.Second
	homeEnvName    = "CROWBAR_HOME"
	fakeServeArg   = "serve"
	fakeExtArg     = "ext"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == fakeServeArg {
		os.Exit(fakeServe())
	}
	if len(os.Args) > 1 && os.Args[1] == fakeExtArg {
		os.Exit(fakeExt(os.Args[2:]))
	}
	os.Exit(runWithCasesScript(m))
}

func runWithCasesScript(
	m *testing.M,
) int {
	flag.Parse()
	dir, err := os.MkdirTemp("", "ek")
	if err != nil {
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()
	self, err := os.Executable()
	if err != nil {
		return 1
	}
	script := filepath.Join(dir, "crowbar")
	body := fmt.Sprintf("#!/bin/sh\nGOCOVERDIR=%q %s=1 %s=\"$(cat \"$CROWBAR_HOME/%s\")\" exec %q -test.run='^TestFakeCases$' \"$@\"\n", flag.Lookup("test.gocoverdir").Value.String(), casesEnv, casesModeEnv, casesModeFile, self)
	if os.WriteFile(script, []byte(body), 0o700) != nil || os.Setenv(casesScriptEnv, script) != nil {
		return 1
	}
	return m.Run()
}

func fakeServe() int {
	socket := filepath.Join(os.Getenv("CROWBAR_HOME"), fakeSocketName)
	if err := os.RemoveAll(socket); err != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: newFake(), ReadHeaderTimeout: testWindow}
	go func() { _ = server.Serve(listener) }()
	_, _ = fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket)
	<-stop
	return 0
}

type fake struct {
	armed atomic.Bool
}

func newFake() http.Handler {
	state := &fake{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", state.reply(`{"status":"ok"}`))
	mux.HandleFunc("POST /v1/extensions/{id}/{verb}", state.reply(`"ok"`))
	mux.HandleFunc("POST /v1/ext/{id}/action", state.action)
	mux.HandleFunc("GET /v1/ext/{id}/status", state.reply(`{"state":"on"}`))
	mux.HandleFunc("POST /v1/relays/{relay}/mcp/{server}", state.relay)
	mux.HandleFunc("POST /testhooks/exit", state.arm)
	mux.HandleFunc("GET /v1/stream", state.stream)
	return mux
}

func (f *fake) reply(
	data string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(`{"success":true,"data":` + data + `}`))
	}
}

func (f *fake) arm(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Fact string }
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Fact == "" {
		http.Error(w, "bad", http.StatusBadRequest)
		return
	}
	f.armed.Store(true)
	w.WriteHeader(http.StatusNoContent)
}

func (f *fake) action(
	w http.ResponseWriter,
	r *http.Request,
) {
	if f.armed.Load() {
		os.Exit(extkit.KillExitCode)
	}
	var body struct{ ID string }
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.ID == "refused" {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"success":false,"code":"conflict","error":"refused"}`))
		return
	}
	f.reply(`{"value":"did-`+body.ID+`"}`)(w, r)
}

func (f *fake) relay(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ RPC json.RawMessage }
	_ = json.NewDecoder(r.Body).Decode(&body)
	f.reply(`{"rpc":`+string(body.RPC)+`}`)(w, r)
}

func (f *fake) stream(
	w http.ResponseWriter,
	r *http.Request,
) {
	conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	var sub map[string]string
	if conn.ReadJSON(&sub) != nil {
		return
	}
	for _, frame := range []string{`{"event":"noise"}`, `{"event":"` + sub["scope"] + `"}`} {
		if conn.WriteMessage(websocket.TextMessage, []byte(frame)) != nil {
			return
		}
	}
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func fakeExt(
	args []string,
) int {
	installsBad := len(args) > 1 && args[0] == "install" && strings.HasSuffix(args[1], fakeBadPackage)
	if installsBad {
		fmt.Fprintln(os.Stderr, "bad package")
		return fakeBadCode
	}
	out := map[string]any{"id": "sample", "version": "1.0.0", "state": "installed"}
	if args[0] == "list" {
		return emit([]any{out})
	}
	return emit(out)
}

func emit(
	value any,
) int {
	if json.NewEncoder(os.Stdout).Encode(value) != nil {
		return 1
	}
	return 0
}

func shortDir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ek")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

func fakeConfig(
	t *testing.T,
) extkit.HarnessConfig {
	t.Helper()
	self, err := os.Executable()
	require.NoError(t, err)
	binary := filepath.Join(shortDir(t), "crowbar")
	body := fmt.Sprintf("#!/bin/sh\nGOCOVERDIR=%q exec %q \"$@\"\n", flag.Lookup("test.gocoverdir").Value.String(), self)
	require.NoError(t, os.WriteFile(binary, []byte(body), 0o700))
	return extkit.HarnessConfig{Binary: binary, Package: "sample-1.0.0.crowbar-ext", HomeEnv: homeEnvName}
}

func openSession(
	t *testing.T,
) (
	ctx context.Context,
	session *extkit.HarnessSession,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testWindow)
	t.Cleanup(cancel)
	session, err := extkit.Open(ctx, fakeConfig(t), shortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close(context.WithoutCancel(ctx))) })
	return ctx, session
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		homeEnv string
		want    extkit.HarnessConfig
		wantErr error
	}{
		{
			name:    "flags",
			homeEnv: homeEnvName,
			args:    []string{"-test.v", "-extension=a.crowbar-ext", "--crowbar=/bin/crowbar"},
			want:    extkit.HarnessConfig{Binary: "/bin/crowbar", Package: "a.crowbar-ext", HomeEnv: homeEnvName},
		},
		{
			name:    "separate values and environment binary",
			homeEnv: homeEnvName,
			args:    []string{"-extension", "a.crowbar-ext"},
			env:     map[string]string{"CROWBAR_EXTKIT_BIN": " /env/crowbar "},
			want:    extkit.HarnessConfig{Binary: "/env/crowbar", Package: "a.crowbar-ext", HomeEnv: homeEnvName},
		},
		{
			name:    "no binary",
			homeEnv: homeEnvName,
			args:    []string{"-extension=a.crowbar-ext"},
			wantErr: extkit.ErrNoBinary,
		},
		{
			name:    "no package",
			homeEnv: homeEnvName,
			args:    []string{"-crowbar=/bin/crowbar"},
			wantErr: extkit.ErrNoPackage,
		},
		{
			name:    "no home env",
			args:    []string{"-extension=a.crowbar-ext", "-crowbar=/bin/crowbar"},
			wantErr: extkit.ErrNoHomeEnv,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireLoad(t, tt.args, tt.env, tt.homeEnv, tt.want, tt.wantErr)
		})
	}
}

func requireLoad(
	t *testing.T,
	args []string,
	env map[string]string,
	homeEnv string,
	want extkit.HarnessConfig,
	wantErr error,
) {
	t.Helper()
	got, err := extkit.LoadConfig(args, func(key string) string { return env[key] }, homeEnv)
	require.ErrorIs(t, err, wantErr)
	require.Equal(t, want, got)
}

func TestSessionRoundTrip(t *testing.T) {
	ctx, session := openSession(t)
	installed, err := session.Install(ctx, "sample-1.0.0.crowbar-ext")
	require.NoError(t, err)
	require.Equal(t, extkit.HarnessInstalled{ID: "sample", Version: "1.0.0", State: "installed"}, installed)
	require.NoError(t, session.Enable(ctx, installed.ID))
	value, err := session.Act(ctx, installed.ID, extkit.HarnessAction{ID: "ping", Origin: extkit.OriginUser})
	require.NoError(t, err)
	require.Equal(t, "did-ping", value)
}
