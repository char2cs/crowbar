package crowbar

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

const (
	casesEnv       = "EXTKIT_FAKE_CASES"
	casesModeEnv   = "EXTKIT_FAKE_MODE"
	casesModeFile  = "mode"
	casesScriptEnv = "EXTKIT_CASES_SCRIPT"
	dispatchEnv    = "EXTKIT_FAKE_DISPATCH"
	CasesGrant     = "secret"
	casesHold      = 600 * time.Millisecond
	casesOffDelay  = 1200 * time.Millisecond
	casesUserLane  = 2
	casesSluggish  = 2 * casesHold / 3
)

type cases struct {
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

func runCases(
	args []string,
) int {
	switch {
	case len(args) > 0 && args[0] == fakeServeArg:
		return serveCases()
	case len(args) > 0 && args[0] == fakeExtArg:
		return casesCLI(args[1:])
	}
	return 0
}

func serveCases() int {
	daemon := newCases(os.Getenv(casesModeEnv))
	socket, err := freeSocket(os.Getenv("CROWBAR_HOME"))
	if err != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: daemon.routes(), ReadHeaderTimeout: TestWindow}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	if _, err := fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket); err != nil {
		return 1
	}
	select {
	case <-stop:
		return 0
	case err := <-served:
		logFailure(err)
		return 1
	}
}

func newCases(
	mode string,
) *cases {
	capacity := casesUserLane
	switch mode {
	case "serial":
		capacity = 1
	case "wide":
		capacity = casesUserLane + casesUserLane
	}
	return &cases{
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

func (e *cases) routes() http.Handler {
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

func (e *cases) send(
	data any,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		raw, err := json.Marshal(map[string]any{"success": true, "data": data})
		logFailure(err)
		write(w, raw)
	}
}

func (e *cases) fail(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	raw, err := json.Marshal(map[string]any{"success": false, "code": code, "error": message})
	logFailure(err)
	w.WriteHeader(status)
	write(w, raw)
}

func (e *cases) power(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	id := r.PathValue("id")
	switch r.PathValue("verb") {
	case "enable":
		e.enabled[id] = true
		if _, held := e.grants[id+":"+CasesGrant]; !held {
			e.grants[id+":"+CasesGrant] = "approved"
		}
	case "disable":
		e.enabled[id] = false
	case "restart":
		e.lingering = 0
	}
	e.send(nil)(w, r)
}

func (e *cases) listGrants(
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

func (e *cases) revoke(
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

func (e *cases) approve(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Extension, Grant string }
	logFailure(json.NewDecoder(r.Body).Decode(&body))
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mode != "unrestoring" {
		e.grants[body.Extension+":"+body.Grant] = "approved"
	}
	e.send(nil)(w, r)
}

func (e *cases) openSpace(
	w http.ResponseWriter,
	r *http.Request,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spaces++
	e.send(map[string]string{"id": fmt.Sprintf("s%d", e.spaces)})(w, r)
}

func (e *cases) status(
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

func (e *cases) hold(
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

func (e *cases) action(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct {
		ID     string
		Values json.RawMessage
	}
	logFailure(json.NewDecoder(r.Body).Decode(&body))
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

func (e *cases) guarded(
	w http.ResponseWriter,
	r *http.Request,
	extension string,
) {
	e.mu.Lock()
	state := e.grants[extension+":"+CasesGrant]
	e.mu.Unlock()
	switch {
	case e.mode == "unclear" && state != "approved":
		e.fail(w, http.StatusInternalServerError, "failed", "boom")
	case e.mode != "open" && state != "approved":
		e.fail(w, http.StatusForbidden, "forbidden", "needs approval: "+CasesGrant)
	default:
		e.send(map[string]string{"value": "ok"})(w, r)
	}
}

func (e *cases) quick(
	w http.ResponseWriter,
	r *http.Request,
) {
	span := time.Duration(0)
	if e.mode == "sluggish" {
		span = casesSluggish
	}
	e.hold(span)
	e.send(map[string]string{"value": "quick"})(w, r)
}

func (e *cases) overLimit(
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

func (e *cases) interop(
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

func (e *cases) pullRequest(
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

func (e *cases) lastEventOrNull() string {
	if e.lastEvent == "" {
		return "null"
	}
	return e.lastEvent
}

func CasesSession(
	t *testing.T,
	mode string,
) (
	ctx context.Context,
	sess *session.Session,
) {
	t.Helper()
	dir := ShortDir(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "home"), config.DirMode))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "home", casesModeFile), []byte(mode), config.FileMode))
	ctx, cancel := context.WithTimeout(context.Background(), TestWindow)
	t.Cleanup(cancel)
	sess, err := session.Open(ctx, config.Config{Binary: os.Getenv(casesScriptEnv), HomeEnv: HomeEnvName}, dir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close(context.WithoutCancel(ctx))) })
	return ctx, sess
}

func CasesSubject(
	id string,
) manifest.Subject {
	return manifest.Subject{ID: id, Package: id + "-1.0.0.crowbar-ext"}
}

func (e *cases) stored(
	w http.ResponseWriter,
	r *http.Request,
	id string,
	values json.RawMessage,
) {
	var request struct {
		IfRevision uint64 `json:"if-revision"`
	}
	logFailure(json.Unmarshal(values, &request))
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case id == "stored.revision":
		e.send(map[string]string{"value": strconv.FormatUint(e.revision, 10)})(w, r)
	case e.mode == "lost-update":
		e.revision = request.IfRevision + 1
		e.send(map[string]string{"value": "written"})(w, r)
	case e.mode == "both-refused":
		e.fail(w, http.StatusConflict, "conflict", "conflict: current revision")
	case request.IfRevision != e.revision && e.mode == "mislabelled":
		e.fail(w, http.StatusInternalServerError, "failed", "boom")
	case request.IfRevision != e.revision:
		e.fail(w, http.StatusConflict, "conflict", "conflict: current revision")
	default:
		e.revision++
		e.send(map[string]string{"value": "written"})(w, r)
	}
}
