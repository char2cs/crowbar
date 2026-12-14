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
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	casesEnv      = "EXTKIT_FAKE_CASES"
	casesModeEnv  = "EXTKIT_FAKE_MODE"
	casesGrant    = "secret"
	casesHold     = 600 * time.Millisecond
	casesOffDelay = 1200 * time.Millisecond
	casesUserLane = 2
)

type casesEngine struct {
	mu        sync.Mutex
	mode      string
	enabled   map[string]bool
	grants    map[string]string
	spaces    int
	busy      int
	crashes   uint64
	lastLimit string
	lingering int
	lastEvent string
	revision  uint64
	lane      chan struct{}
}

func TestFakeCases(t *testing.T) {
	if os.Getenv(casesEnv) == "" {
		return
	}
	args := flag.Args()
	code := 0
	switch {
	case len(args) > 0 && args[0] == "serve":
		code = serveCases()
	case len(args) > 0 && args[0] == "ext":
		code = casesCLI(args[1:])
	}
	os.Exit(code)
}

func serveCases() int {
	engine := newCasesEngine(os.Getenv(casesModeEnv))
	socket := filepath.Join(os.Getenv("CROWBAR_HOME"), "crowbar.sock")
	if os.RemoveAll(socket) != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: engine.routes(), ReadHeaderTimeout: testWindow}
	go func() { _ = server.Serve(listener) }()
	_, _ = fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket)
	<-stop
	return 0
}

func newCasesEngine(
	mode string,
) *casesEngine {
	capacity := casesUserLane
	switch mode {
	case "serial":
		capacity = 1
	case "wide":
		capacity = casesUserLane + casesUserLane
	}
	return &casesEngine{
		mode:    mode,
		enabled: map[string]bool{},
		grants:  map[string]string{},
		lane:    make(chan struct{}, capacity),
	}
}

func casesCLI(
	args []string,
) int {
	out := []any{}
	if args[0] == "install" {
		id, _, _ := strings.Cut(filepath.Base(args[1]), "-")
		out = []any{map[string]string{"id": id, "version": "1.0.0", "state": "installed"}}
	}
	var value any = out
	if len(out) == 1 {
		value = out[0]
	}
	if json.NewEncoder(os.Stdout).Encode(value) != nil {
		return 1
	}
	return 0
}

func (e *casesEngine) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", e.send(map[string]string{"status": "ok"}))
	mux.HandleFunc("POST /v1/extensions/{id}/{verb}", e.power)
	mux.HandleFunc("GET /v1/permissions", e.listGrants)
	mux.HandleFunc("DELETE /v1/permissions/{id}", e.revoke)
	mux.HandleFunc("POST /v1/permissions", e.approve)
	mux.HandleFunc("POST /v1/spaces", e.openSpace)
	mux.HandleFunc("GET /v1/ext/{id}/status", e.status)
	mux.HandleFunc("POST /v1/ext/{id}/action", e.action)
	return mux
}

func (e *casesEngine) send(
	data any,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		raw, _ := json.Marshal(map[string]any{"success": true, "data": data})
		_, _ = w.Write(raw)
	}
}

func (e *casesEngine) fail(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	raw, _ := json.Marshal(map[string]any{"success": false, "code": code, "error": message})
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func (e *casesEngine) power(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	id := r.PathValue("id")
	switch r.PathValue("verb") {
	case "enable":
		e.enabled[id] = true
		if _, held := e.grants[id+":"+casesGrant]; !held {
			e.grants[id+":"+casesGrant] = "approved"
		}
	case "disable":
		e.enabled[id] = false
	case "restart":
		e.lingering = 0
	}
	e.send(nil)(w, r)
}

func (e *casesEngine) listGrants(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	views := []map[string]string{}
	for id, state := range e.grants {
		extension, capability, _ := strings.Cut(id, ":")
		views = append(views, map[string]string{"extension": extension, "capability": capability, "state": state})
	}
	e.send(views)(w, r)
}

func (e *casesEngine) revoke(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mode != "sticky" {
		e.grants[r.PathValue("id")] = "needs-approval"
	}
	e.send(nil)(w, r)
}

func (e *casesEngine) approve(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Extension, Grant string }
	_ = json.NewDecoder(r.Body).Decode(&body)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mode != "unrestoring" {
		e.grants[body.Extension+":"+body.Grant] = "approved"
	}
	e.send(nil)(w, r)
}

func (e *casesEngine) openSpace(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spaces++
	e.send(map[string]string{"id": fmt.Sprintf("s%d", e.spaces)})(w, r)
}

func (e *casesEngine) status(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mode == "bad-status" {
		e.send("unreadable")(w, r)
		return
	}
	instances := e.busy + e.lingering
	if e.spaces > 0 {
		instances++
	}
	e.send(map[string]any{"instances": instances, "crashes": e.crashes, "lastLimit": e.lastLimit})(w, r)
}

func (e *casesEngine) hold(
	span time.Duration,
) {
	e.lane <- struct{}{}
	e.mu.Lock()
	e.busy++
	e.mu.Unlock()
	timer := time.NewTimer(span)
	<-timer.C
	e.mu.Lock()
	e.busy--
	e.mu.Unlock()
	<-e.lane
}

func (e *casesEngine) action(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct {
		ID     string
		Values json.RawMessage
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	extension := r.PathValue("id")
	switch body.ID {
	case "guarded":
		e.guarded(w, r, extension)
	case "slow":
		e.hold(casesHold)
		e.send(map[string]string{"value": "slow"})(w, r)
	case "quick":
		e.quick(w, r)
	case "refused":
		e.fail(w, http.StatusConflict, "conflict", "refused")
	case "stored.revision", "stored.write":
		e.stored(w, r, body.ID, body.Values)
	case "faulty.memory", "faulty.loop":
		e.overLimit(w, r, body.ID)
	default:
		e.interop(w, r, body.ID, body.Values)
	}
}

func (e *casesEngine) guarded(
	w http.ResponseWriter,
	r *http.Request,
	extension string,
) {
	e.mu.Lock()
	state := e.grants[extension+":"+casesGrant]
	e.mu.Unlock()
	switch {
	case e.mode == "unclear" && state != "approved":
		e.fail(w, http.StatusInternalServerError, "failed", "boom")
	case e.mode != "open" && state != "approved":
		e.fail(w, http.StatusForbidden, "forbidden", "needs approval: "+casesGrant)
	default:
		e.send(map[string]string{"value": "ok"})(w, r)
	}
}

func (e *casesEngine) quick(
	w http.ResponseWriter,
	r *http.Request,
) {
	span := time.Duration(0)
	if e.mode == "sluggish" {
		span = 2 * casesHold / 3
	}
	e.hold(span)
	e.send(map[string]string{"value": "quick"})(w, r)
}

func (e *casesEngine) overLimit(
	w http.ResponseWriter,
	r *http.Request,
	fault string,
) {
	if e.mode == "tolerant" {
		e.send(map[string]string{"value": "fine"})(w, r)
		return
	}
	e.mu.Lock()
	e.crashes++
	if fault == "faulty.loop" {
		e.lastLimit = "cpu"
	}
	if e.mode == "leaky" {
		e.lingering = 1
	}
	e.mu.Unlock()
	e.fail(w, http.StatusInternalServerError, "failed", "trap")
}

func (e *casesEngine) interop(
	w http.ResponseWriter,
	r *http.Request,
	id string,
	values json.RawMessage,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	forgeOn := e.enabled["forge"]
	switch id {
	case "consumer.available":
		e.send(map[string]string{"value": fmt.Sprint(forgeOn || e.mode == "stale-available")})(w, r)
	case "consumer.pull-request":
		e.pullRequest(w, r)
	case "forge.change-pr":
		payload := `{"repo":` + string(values) + `,"pr":{"number":7}}`
		if e.mode != "deaf" {
			e.lastEvent = `{"id":"e","name":"forge.pr-changed","payload":` + payload + `}`
		}
		e.send(map[string]string{"value": payload})(w, r)
	case "consumer.last-event":
		e.send(map[string]string{"value": e.lastEventOrNull()})(w, r)
	default:
		e.send(map[string]string{"value": "did-" + id})(w, r)
	}
}

func (e *casesEngine) pullRequest(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch {
	case e.enabled["forge"]:
		e.send(map[string]string{"value": `{"some":{"number":7}}`})(w, r)
	case e.mode == "no-error-off":
		e.send(map[string]string{"value": "null"})(w, r)
	default:
		if e.mode == "slow-off" {
			timer := time.NewTimer(casesOffDelay)
			<-timer.C
		}
		e.fail(w, http.StatusServiceUnavailable, "unavailable", "unavailable: forge is off")
	}
}

func (e *casesEngine) lastEventOrNull() string {
	if e.lastEvent == "" {
		return "null"
	}
	return e.lastEvent
}

func casesSession(
	t *testing.T,
	mode string,
) (
	ctx context.Context,
	session *extkit.HarnessSession,
) {
	t.Helper()
	self, err := os.Executable()
	require.NoError(t, err)
	script := filepath.Join(shortDir(t), "crowbar")
	body := fmt.Sprintf("#!/bin/sh\n%s=1 %s=%s exec %q -test.run='^TestFakeCases$' \"$@\"\n", casesEnv, casesModeEnv, mode, self)
	require.NoError(t, os.WriteFile(script, []byte(body), 0o700))
	ctx, cancel := context.WithTimeout(context.Background(), testWindow)
	t.Cleanup(cancel)
	session, err = extkit.Open(ctx, extkit.HarnessConfig{Binary: script}, shortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close(context.WithoutCancel(ctx))) })
	return ctx, session
}

func casesSubject(
	id string,
) extkit.RerunSubject {
	return extkit.RerunSubject{ID: id, Package: id + "-1.0.0.crowbar-ext"}
}

func TestApprovals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "a revoked grant fails the call and approving restores it"},
		{name: "a revoke that leaves the call open", mode: "open", wantErr: extkit.ErrStillCallable},
		{name: "a failure that does not say needs approval", mode: "unclear", wantErr: extkit.ErrNoClearResult},
		{name: "a revoke the engine does not record", mode: "sticky", wantErr: extkit.ErrGrantState},
		{name: "an approval that does not restore the grant", mode: "unrestoring", wantErr: extkit.ErrGrantState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, session := casesSession(t, tt.mode)
			probe := extkit.HarnessAction{ID: "guarded", Origin: extkit.OriginUser}
			err := session.Approvals(ctx, casesSubject("sample"), casesGrant, probe)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestApprovalsNamesAnUnknownGrant(t *testing.T) {
	t.Parallel()
	ctx, session := casesSession(t, "")
	probe := extkit.HarnessAction{ID: "guarded", Origin: extkit.OriginUser}
	err := session.Approvals(ctx, casesSubject("sample"), "absent", probe)
	require.ErrorIs(t, err, extkit.ErrGrantUnknown)
}
