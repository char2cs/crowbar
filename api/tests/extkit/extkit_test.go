package extkit_test

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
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
	flagExtension  = "extension"
	flagCrowbar    = "crowbar"
	flagSubject    = "subject"

	packageTestPattern = "^TestPackage$"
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
	flag.String(flagExtension, "", "extension package to run the delivery gate against")
	flag.String(flagCrowbar, "", "crowbar binary to run the delivery gate with")
	flag.String(flagSubject, "", "JSON file with the seed, inputs, update and migrate of the subject")
	flag.Parse()
	if flag.Lookup(flagExtension).Value.String() != "" && flag.Set("test.run", packageTestPattern) != nil {
		return 1
	}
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
	mux.HandleFunc("DELETE /testhooks/exit", state.disarm)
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

func (f *fake) disarm(
	w http.ResponseWriter,
	_ *http.Request,
) {
	f.armed.Store(false)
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

func TestPackage(t *testing.T) {
	path := flag.Lookup(flagExtension).Value.String()
	if path == "" {
		t.Skip("no -extension: the delivery gate runs only against a built package")
	}
	config, err := extkit.LoadConfig(os.Args[1:], os.Getenv, homeEnvName)
	require.NoError(t, err)
	subject, err := extkit.LoadSubject(config.Package)
	require.NoError(t, err)
	if file := flag.Lookup(flagSubject).Value.String(); file != "" {
		subject, err = extkit.ApplySubjectFile(subject, file)
		require.NoError(t, err)
	}
	openCtx, cancel := context.WithTimeout(context.Background(), caseWindow)
	defer cancel()
	session, err := extkit.Open(openCtx, config, shortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close(context.Background())) })
	var report extkit.Report
	for _, step := range packageSteps(session, subject) {
		t.Run(step.name, func(t *testing.T) { requireStep(t, &report, step) })
	}
	if line := report.Line(); line != "" {
		t.Log(line)
	}
}

type packageStep struct {
	name string
	run  func(context.Context) error
}

func packageSteps(
	session *extkit.HarnessSession,
	subject extkit.RerunSubject,
) (
	steps []packageStep,
) {
	steps = append(steps, packageStep{name: "OffOn", run: func(ctx context.Context) error { return session.OffOn(ctx, subject) }})
	for _, id := range subject.Actions {
		steps = append(steps, packageStep{name: "Rerun/" + id, run: func(ctx context.Context) error { return session.Rerun(ctx, withActions(subject, id)) }})
	}
	for _, event := range subject.Events {
		steps = append(steps, packageStep{name: "Redeliver/" + event, run: func(ctx context.Context) error { return session.Redeliver(ctx, withEvents(subject, event)) }})
	}
	return append(steps, packageStep{name: "KillWrite", run: func(ctx context.Context) error { return session.KillWrite(ctx, subject) }})
}

func requireStep(
	t *testing.T,
	report *extkit.Report,
	step packageStep,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), caseWindow)
	defer cancel()
	err := step.run(ctx)
	skip, skipped := extkit.SkipOf(step.name, err)
	if !skipped {
		require.NoError(t, err)
		return
	}
	report.Record(skip)
	t.Skip(skip.Reason)
}

func withActions(
	subject extkit.RerunSubject,
	id string,
) extkit.RerunSubject {
	subject.Actions = []string{id}
	return subject
}

func withEvents(
	subject extkit.RerunSubject,
	event string,
) extkit.RerunSubject {
	subject.Events = []string{event}
	return subject
}

func TestPackageRunsStandalone(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)
	pack := samplePackage(t, "1.0.0")
	subjectFile := filepath.Join(t.TempDir(), "subject.json")
	seed := `{"seed":[{"id":"sample.make","values":{"name":"seed"},"origin":"user"}],"update":"` + samplePackage(t, "2.0.0") + `","migrate":"` + storagePackage(t, "3.0.0", 2) + `"}`
	require.NoError(t, os.WriteFile(subjectFile, []byte(seed), 0o600))
	bundled := identifiedPackage(t, "git", "1.0.0", 0)
	tests := []struct {
		name    string
		args    []string
		binary  string
		wantOut []string
		wantErr bool
	}{
		{
			name:   "runs every action and event as a named subtest",
			args:   []string{"-extension=" + pack, "-subject=" + subjectFile},
			binary: fakeEngineBinary(t, ""),
			wantOut: []string{
				"--- PASS: TestPackage/OffOn", "--- PASS: TestPackage/Rerun/sample.make",
				"--- PASS: TestPackage/Redeliver/space.opened", "--- PASS: TestPackage/KillWrite",
			},
		},
		{
			name:   "steps not applicable to a bundled subject are skipped and listed",
			args:   []string{"-extension=" + bundled},
			binary: fakeEngineBinary(t, bundledBug+bundled),
			wantOut: []string{
				"--- SKIP: TestPackage/OffOn", "--- SKIP: TestPackage/KillWrite", "--- PASS: TestPackage/Rerun/sample.make",
				"skipped: OffOn (", "KillWrite (", "PASS",
			},
		},
		{
			name:    "missing crowbar binary fails with the no-binary text",
			args:    []string{"-extension=" + pack},
			wantOut: []string{extkit.ErrNoBinary.Error()},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runPackageProcess(t, self, tt.args, tt.binary)
			require.Equal(t, tt.wantErr, err != nil, out)
			requireContainsAll(t, out, tt.wantOut)
		})
	}
}

func requireContainsAll(
	t *testing.T,
	out string,
	wants []string,
) {
	t.Helper()
	for _, want := range wants {
		require.Contains(t, out, want)
	}
}

func runPackageProcess(
	t *testing.T,
	self string,
	args []string,
	binary string,
) (
	out string,
	err error,
) {
	t.Helper()
	args = append([]string{"-test.v"}, args...)
	if binary != "" {
		args = append(args, "-crowbar="+binary)
	}
	cmd := exec.CommandContext(t.Context(), self, args...)
	cmd.Env = append(os.Environ(), "CROWBAR_EXTKIT_BIN=")
	raw, err := cmd.CombinedOutput()
	return string(raw), err
}
