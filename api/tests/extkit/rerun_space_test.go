package extkit_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	engineEnv       = "EXTKIT_FAKE_ENGINE"
	bugEnv          = "EXTKIT_FAKE_BUG"
	stateFile       = "world.json"
	addressFile     = "world.sock"
	ownerID         = "sample"
	bundledBug      = "bundled="
	foreignBug      = "foreign"
	dupBug          = "dup"
	refuseBug       = "refuse"
	driftBug        = "drift"
	shutdownBug     = "shutdown"
	lateKillBug     = "latekill"
	slowDeleteBug   = "slowdelete"
	goneDeleteBug   = "gonedelete"
	stuckDeleteBug  = "stuckdelete"
	failDeleteBug   = "faildelete"
	refuseDeleteBug = "refusedelete"
	closeOpsBug     = "closeops"

	stateAccepted  = "accepted"
	stateRunning   = "running"
	stateSucceeded = "succeeded"
	stateFailed    = "failed"
	staleAction    = "sample.stale"
	flakyAction    = "sample.flaky"
	flakyRefusals  = 2
	envelopeOK     = `{"success":true,"data":`
	envelopeClose  = `}`
)

type fakeFolder struct {
	ID       string
	Space    string
	OwnerKey string
	Detached bool
}

type fakeThread struct {
	ID     string
	Space  string
	Folder string
}

type fakePending struct {
	Event  string
	Space  string
	Thread string
}

type fakeWorld struct {
	Installed bool
	Enabled   bool
	Version   string
	Digest    string
	Seq       int
	Spaces    []string
	Folders   []fakeFolder
	Threads   []fakeThread
	Pending   []fakePending
	Emitted   []string
	Keys      map[string]string
	Roots     map[string]string
	Taken     []string
	Retried   []string
	Refusals  int
	Deletions []string
}

type fakeEngine struct {
	mu    sync.Mutex
	home  string
	bug   string
	armed string
	world fakeWorld
}

func TestFakeEngine(t *testing.T) {
	if os.Getenv(engineEnv) == "" {
		return
	}
	args := flag.Args()
	code := 0
	switch {
	case len(args) > 0 && args[0] == "serve":
		code = serveFake()
	case len(args) > 0 && args[0] == "ext":
		code = runFakeCLI(args[1:])
	}
	os.Exit(code)
}

func serveFake() int {
	home := os.Getenv("CROWBAR_HOME")
	engine := &fakeEngine{home: home, bug: os.Getenv(bugEnv)}
	engine.load()
	engine.bundle()
	engine.boot()
	socket := filepath.Join(home, "crowbar.sock")
	if os.RemoveAll(socket) != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil || os.WriteFile(filepath.Join(home, addressFile), []byte(socket), 0o600) != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: engine.routes(), ReadHeaderTimeout: testWindow}
	go func() { _ = server.Serve(listener) }()
	_, _ = fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket)
	<-stop
	if engine.bug == shutdownBug {
		engine.mu.Lock()
		engine.commit(engine.armed)
	}
	return 0
}

func (e *fakeEngine) load() {
	raw, err := os.ReadFile(filepath.Join(e.home, stateFile))
	if err == nil {
		_ = json.Unmarshal(raw, &e.world)
	}
	if e.world.Keys == nil {
		e.world.Keys = map[string]string{}
	}
	if e.world.Roots == nil {
		e.world.Roots = map[string]string{}
	}
}

func (e *fakeEngine) bundle() {
	path, bundled := strings.CutPrefix(e.bug, bundledBug)
	if !bundled {
		return
	}
	version, digest, readable := readPackage(path)
	if !readable {
		os.Exit(1)
	}
	e.world.Installed, e.world.Version, e.world.Digest = true, version, digest
}

func readPackage(
	path string,
) (
	version string,
	digest string,
	readable bool,
) {
	subject, err := extkit.LoadSubject(path)
	raw, readErr := os.ReadFile(path)
	sum := sha256.Sum256(raw)
	return subject.Version, hex.EncodeToString(sum[:]), err == nil && readErr == nil
}

func (e *fakeEngine) treeOwner() string {
	if e.bug == foreignBug {
		return "someone-else"
	}
	return ownerID
}

func (e *fakeEngine) listedID() string {
	if strings.HasPrefix(e.bug, bundledBug) {
		return "git"
	}
	return ownerID
}

func (e *fakeEngine) commit(
	fact string,
) {
	raw, _ := json.Marshal(e.world)
	tmp := filepath.Join(e.home, stateFile+".tmp")
	_ = os.WriteFile(tmp, raw, 0o600)
	_ = os.Rename(tmp, filepath.Join(e.home, stateFile))
	if fact != "" && e.armed == fact {
		os.Exit(extkit.KillExitCode)
	}
}

func (e *fakeEngine) boot() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reconcile()
	e.deliver()
}

func (e *fakeEngine) reconcile() {
	if e.world.Installed {
		e.reclaim()
		return
	}
	e.detachOwned()
}

func (e *fakeEngine) nextID(
	prefix string,
) string {
	e.world.Seq++
	return prefix + strconv.Itoa(e.world.Seq)
}

func (e *fakeEngine) upsertFolder(
	space string,
	key string,
) string {
	for _, existing := range e.world.Folders {
		sameKey := existing.Space == space && existing.OwnerKey == key
		if sameKey && e.bug != dupBug {
			return existing.ID
		}
	}
	made := fakeFolder{ID: e.nextID("f"), Space: space, OwnerKey: key}
	e.world.Folders = append(e.world.Folders, made)
	e.commit("folder.created")
	return made.ID
}

func (e *fakeEngine) emit(
	event string,
	space string,
	thread string,
) {
	e.world.Emitted = append(e.world.Emitted, event)
	e.world.Pending = append(e.world.Pending, fakePending{Event: event, Space: space, Thread: thread})
	e.commit(event)
	e.deliver()
}

func (e *fakeEngine) deliver() {
	for len(e.world.Pending) > 0 {
		next := e.world.Pending[0]
		if e.world.Installed && e.world.Enabled {
			e.handle(next)
		}
		e.world.Pending = e.world.Pending[1:]
		e.commit("")
	}
}

func (e *fakeEngine) handle(
	pending fakePending,
) {
	if pending.Event == "space.opened" {
		e.upsertFolder(pending.Space, "home")
		return
	}
	e.upsertFolder(pending.Space, "notes-"+pending.Thread)
}

func (e *fakeEngine) holdsThread(
	owned fakeFolder,
) bool {
	return slices.ContainsFunc(e.world.Threads, func(held fakeThread) bool { return held.Folder == owned.ID })
}

func (e *fakeEngine) detachOwned() {
	for index := 0; index < len(e.world.Folders); {
		if e.holdsThread(e.world.Folders[index]) && e.bug != "lose" {
			e.world.Folders[index].Detached = true
			e.commit("folder.changed")
			index++
			continue
		}
		e.world.Folders = slices.Delete(e.world.Folders, index, index+1)
		e.commit("folder.deleted")
	}
	e.commit("decorations.changed")
}

func (e *fakeEngine) attach(
	index int,
) {
	if e.bug != "dupreclaim" {
		e.world.Folders[index].Detached = false
		return
	}
	again := e.world.Folders[index]
	again.ID, again.Detached = e.nextID("f"), false
	e.world.Folders = append(e.world.Folders, again)
}

func (e *fakeEngine) reclaim() {
	for index := range e.world.Folders {
		if !e.world.Folders[index].Detached {
			continue
		}
		e.attach(index)
		e.commit("folder.changed")
	}
}

func (e *fakeEngine) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", e.reply(`{"status":"ok"}`))
	mux.HandleFunc("POST /testhooks/exit", e.arm)
	mux.HandleFunc("DELETE /testhooks/exit", e.disarm)
	mux.HandleFunc("GET /v1/extensions", e.locked(e.list))
	mux.HandleFunc("POST /v1/extensions", e.locked(e.install))
	mux.HandleFunc("DELETE /v1/extensions/{id}", e.locked(e.uninstall))
	mux.HandleFunc("POST /v1/extensions/{id}/{verb}", e.locked(e.power))
	mux.HandleFunc("GET /v1/spaces", e.locked(e.spaces))
	mux.HandleFunc("POST /v1/spaces", e.locked(e.openSpace))
	mux.HandleFunc("DELETE /v1/spaces/{space}", e.locked(e.closeSpace))
	mux.HandleFunc("GET /v1/spaces/{space}/tree", e.locked(e.tree))
	mux.HandleFunc("POST /v1/spaces/{space}/threads", e.locked(e.createThread))
	mux.HandleFunc("GET /v1/spaces/{space}/threads/{thread}", e.locked(e.thread))
	mux.HandleFunc("POST /v1/ext/{id}/action", e.locked(e.action))
	mux.HandleFunc("POST /v1/spaces/{space}/threads/{thread}/retry", e.locked(e.retry))
	e.routeCauses(mux)
	return mux
}

func (e *fakeEngine) reply(
	data string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(envelopeOK + data + envelopeClose))
	}
}

func (e *fakeEngine) locked(
	next http.HandlerFunc,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		e.mu.Lock()
		defer e.mu.Unlock()
		next(w, r)
	}
}

func (e *fakeEngine) send(
	w http.ResponseWriter,
	value any,
) {
	raw, _ := json.Marshal(value)
	e.reply(string(raw))(w, nil)
}

func (e *fakeEngine) refuse(
	w http.ResponseWriter,
	status int,
) {
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"success":false,"code":"refused","error":"refused"}`))
}

func (e *fakeEngine) arm(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Fact string }
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Fact == "" {
		http.Error(w, "bad", http.StatusBadRequest)
		return
	}
	e.mu.Lock()
	e.armed = body.Fact
	e.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (e *fakeEngine) disarm(
	w http.ResponseWriter,
	_ *http.Request,
) {
	if e.bug == lateKillBug {
		os.Exit(extkit.KillExitCode)
	}
	e.mu.Lock()
	e.armed = ""
	e.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (e *fakeEngine) state() string {
	if e.world.Enabled {
		return "on"
	}
	return "off"
}

func (e *fakeEngine) list(
	w http.ResponseWriter,
	_ *http.Request,
) {
	held := []map[string]string{}
	if e.world.Installed {
		held = append(held, map[string]string{"id": e.listedID(), "version": e.world.Version, "state": e.state(), "digest": e.world.Digest})
	}
	e.send(w, map[string]any{"extensions": held})
}

func (e *fakeEngine) install(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Path string }
	_ = json.NewDecoder(r.Body).Decode(&body)
	version, digest, readable := readPackage(body.Path)
	if !readable || e.listedID() != ownerID {
		e.refuse(w, http.StatusBadRequest)
		return
	}
	e.world.Installed, e.world.Version, e.world.Digest = true, version, digest
	e.commit("extension.changed")
	e.reclaim()
	e.send(w, extkit.HarnessInstalled{ID: ownerID, Version: e.world.Version, State: e.state()})
}

func (e *fakeEngine) uninstall(
	w http.ResponseWriter,
	_ *http.Request,
) {
	e.world.Installed, e.world.Enabled = false, false
	e.commit("extension.changed")
	e.detachOwned()
	e.send(w, extkit.HarnessInstalled{ID: ownerID, State: "removed"})
}

func (e *fakeEngine) power(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !e.world.Installed {
		e.refuse(w, http.StatusNotFound)
		return
	}
	switch r.PathValue("verb") {
	case "enable":
		e.world.Enabled = true
		e.commit("extension.changed")
	case "disable":
		e.world.Enabled = false
		e.commit("extension.changed")
		e.commit("decorations.changed")
	}
	e.send(w, "ok")
}

func (e *fakeEngine) spaces(
	w http.ResponseWriter,
	_ *http.Request,
) {
	listed := []map[string]string{}
	for _, id := range e.world.Spaces {
		listed = append(listed, map[string]string{"id": id})
	}
	e.send(w, listed)
}

func (e *fakeEngine) openSpace(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Path string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := e.nextID("s")
	e.world.Roots[id] = body.Path
	e.world.Spaces = append(e.world.Spaces, id)
	e.emit("space.opened", id, "")
	e.send(w, map[string]string{"id": id})
}

func (e *fakeEngine) closeSpace(
	w http.ResponseWriter,
	r *http.Request,
) {
	if e.bug == refuseDeleteBug {
		e.refuse(w, http.StatusInternalServerError)
		return
	}
	e.world.Spaces = slices.DeleteFunc(e.world.Spaces, func(id string) bool { return id == r.PathValue("space") })
	deletion := e.nextID("d")
	e.world.Deletions = append(e.world.Deletions, deletion)
	e.commit("")
	w.WriteHeader(http.StatusAccepted)
	e.send(w, map[string]any{"operation": map[string]string{"id": deletion, "state": stateAccepted}})
}

func (e *fakeEngine) operationFrames() (
	frames []string,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	final := stateSucceeded
	switch e.bug {
	case failDeleteBug:
		final = stateFailed
	case stuckDeleteBug:
		final = ""
	}
	for _, id := range e.world.Deletions {
		if e.bug == slowDeleteBug || e.bug == stuckDeleteBug {
			frames = append(frames, operationFrame(id, stateRunning))
		}
		if e.bug == goneDeleteBug {
			frames = append(frames, fmt.Sprintf(`{"t":"entity","kind":"operation","id":%q,"gone":true}`, id))
			continue
		}
		if final != "" {
			frames = append(frames, operationFrame(id, final))
		}
	}
	return frames
}

func operationFrame(
	id string,
	state string,
) string {
	return fmt.Sprintf(`{"t":"entity","kind":"operation","id":%q,"data":{"id":%q,"state":%q}}`, id, id, state)
}

func (e *fakeEngine) tree(
	w http.ResponseWriter,
	r *http.Request,
) {
	space := r.PathValue("space")
	folders, threads := []map[string]any{}, []map[string]string{}
	for _, owned := range e.world.Folders {
		if owned.Space == space {
			folders = append(folders, map[string]any{
				"id": owned.ID, "owner": e.treeOwner(), "ownerKey": owned.OwnerKey,
				"detached": owned.Detached, "state": map[string]string{"kind": "ready"},
			})
		}
	}
	for _, held := range e.world.Threads {
		if held.Space == space {
			threads = append(threads, map[string]string{"thread": held.ID, "folderId": held.Folder})
		}
	}
	e.send(w, map[string]any{"folders": folders, "threads": threads})
}

func (e *fakeEngine) createThread(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct {
		ID, Folder string
		Footers    []struct {
			Submit string
			Values struct{ Name string }
		}
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.ID != "" && e.holds(body.ID) {
		e.send(w, map[string]string{"id": body.ID})
		return
	}
	space := r.PathValue("space")
	for _, footer := range body.Footers {
		if footer.Submit != "sample.submit" {
			e.refuse(w, http.StatusBadRequest)
			return
		}
		body.Folder = e.upsertFolder(space, "board-"+footer.Values.Name)
	}
	made := e.addThread(space, body.Folder, body.ID)
	e.send(w, map[string]string{"id": made})
}

func (e *fakeEngine) addThread(
	space string,
	folder string,
	id string,
) string {
	if id == "" {
		id = e.nextID("t")
	}
	made := fakeThread{ID: id, Space: space, Folder: folder}
	e.world.Threads = append(e.world.Threads, made)
	e.emit("thread.created", space, made.ID)
	return made.ID
}

func (e *fakeEngine) thread(
	w http.ResponseWriter,
	r *http.Request,
) {
	found := slices.ContainsFunc(e.world.Threads, func(held fakeThread) bool { return held.ID == r.PathValue("thread") })
	if !found {
		e.refuse(w, http.StatusNotFound)
		return
	}
	e.send(w, "ok")
}

func (e *fakeEngine) retry(
	w http.ResponseWriter,
	r *http.Request,
) {
	found := slices.ContainsFunc(e.world.Threads, func(held fakeThread) bool { return held.ID == r.PathValue("thread") })
	if !found {
		e.refuse(w, http.StatusNotFound)
		return
	}
	e.world.Retried = append(e.world.Retried, r.PathValue("thread"))
	e.commit("")
	e.send(w, map[string]string{"id": r.PathValue("thread")})
}

func (e *fakeEngine) action(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct {
		ID       string
		Values   struct{ Name string }
		SpaceID  string
		FolderID string
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.ID == "sample.remove" {
		e.removeOwned(w, body.SpaceID, body.FolderID)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	saved, seen := e.world.Keys[key]
	repeated := seen && key != ""
	if repeated && e.bug != "nokey" {
		e.send(w, map[string]string{"value": saved})
		return
	}
	flakyRefused := body.ID == flakyAction && e.world.Refusals < flakyRefusals
	if body.ID == staleAction || flakyRefused {
		e.refuseStale(w)
		return
	}
	known := body.ID == "sample.make" || body.ID == "sample.noop" || body.ID == flakyAction
	if !e.world.Enabled || !known {
		e.refuse(w, http.StatusConflict)
		return
	}
	if body.ID == "sample.make" || body.ID == flakyAction {
		e.make(body.SpaceID, body.Values.Name)
	}
	if key != "" {
		e.world.Keys[key] = "did-" + body.ID
	}
	e.commit("")
	e.send(w, map[string]string{"value": "did-" + body.ID})
}

func (e *fakeEngine) refuseStale(
	w http.ResponseWriter,
) {
	e.world.Refusals++
	e.commit("")
	status := http.StatusConflict
	if e.bug == driftBug && e.world.Refusals > 1 {
		status = http.StatusBadRequest
	}
	e.refuse(w, status)
}

func (e *fakeEngine) make(
	space string,
	name string,
) {
	folder := e.upsertFolder(space, "board-"+name)
	if e.holdsThread(fakeFolder{ID: folder}) && e.bug != "nokey" {
		return
	}
	e.addThread(space, folder, "")
}

func runFakeCLI(
	args []string,
) int {
	home := os.Getenv("CROWBAR_HOME")
	socket, err := os.ReadFile(filepath.Join(home, addressFile))
	if err != nil || len(args) == 0 {
		return 1
	}
	method, path, body := http.MethodGet, "/v1/extensions", ""
	switch args[0] {
	case "install":
		method, body = http.MethodPost, `{"path":`+strconv.Quote(args[1])+`}`
	case "uninstall":
		method, path = http.MethodDelete, path+"/"+args[1]
	}
	client := &http.Client{Transport: &http.Transport{DialContext: dialer(string(socket))}}
	request, err := http.NewRequestWithContext(context.Background(), method, "http://crowbar.local"+path, strings.NewReader(body))
	if err != nil {
		return 1
	}
	response, err := client.Do(request)
	if err != nil {
		return 1
	}
	defer func() { _ = response.Body.Close() }()
	var env struct{ Data json.RawMessage }
	if json.NewDecoder(response.Body).Decode(&env) != nil || response.StatusCode >= http.StatusBadRequest {
		return 1
	}
	_, _ = fmt.Fprintln(os.Stdout, string(cliData(args[0], env.Data)))
	return 0
}

func cliData(
	command string,
	data json.RawMessage,
) json.RawMessage {
	var listed struct{ Extensions json.RawMessage }
	if command != "list" || json.Unmarshal(data, &listed) != nil {
		return data
	}
	return listed.Extensions
}

func dialer(
	socket string,
) func(context.Context, string, string) (net.Conn, error) {
	return func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}
}

func fakeEngineBinary(
	t *testing.T,
	bug string,
) string {
	t.Helper()
	self, err := os.Executable()
	require.NoError(t, err)
	script := filepath.Join(shortDir(t), "crowbar")
	body := fmt.Sprintf("#!/bin/sh\n%s=1 %s=%s exec %q -test.run='^TestFakeEngine$' \"$@\"\n", engineEnv, bugEnv, bug, self)
	require.NoError(t, os.WriteFile(script, []byte(body), 0o700))
	return script
}

func TestSeedSurfacesRefusedAction(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Seed = []extkit.HarnessAction{{ID: "sample.refused", Origin: extkit.OriginUser}}
	require.Error(t, session.OffOn(ctx, subject))
}

func readWorld(
	t *testing.T,
	session *extkit.HarnessSession,
) (
	world fakeWorld,
) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(session.Home().Root, stateFile))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &world))
	return world
}

func ownerKeys(
	world fakeWorld,
) (
	keys []string,
) {
	for _, folder := range world.Folders {
		keys = append(keys, folder.OwnerKey)
	}
	return keys
}

func TestSeedResolvesTokens(t *testing.T) {
	tests := []struct {
		name    string
		pending []string
		values  string
		want    func(world fakeWorld) string
	}{
		{
			name:   "space id",
			values: `{"name":"{space.id}"}`,
			want:   func(world fakeWorld) string { return "board-" + world.Spaces[0] },
		},
		{
			name:   "space root",
			values: `{"name":"{space.root}"}`,
			want:   func(world fakeWorld) string { return "board-" + world.Roots[world.Spaces[0]] },
		},
		{
			name:    "pending thread id",
			pending: []string{"first", "second"},
			values:  `{"name":"{thread.id}"}`,
			want:    func(world fakeWorld) string { return "board-" + world.Threads[1].ID },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, "")
			subject.Pending = tt.pending
			subject.Seed = []extkit.HarnessAction{{ID: "sample.make", Values: json.RawMessage(tt.values), Origin: extkit.OriginUser}}
			require.NoError(t, session.OffOn(ctx, subject))
			world := readWorld(t, session)
			require.Contains(t, ownerKeys(world), tt.want(world))
		})
	}
}

func TestSeedRefusesUnknownToken(t *testing.T) {
	tests := []struct {
		name   string
		values string
		token  string
	}{
		{name: "unbound thread", values: `{"name":"{thread.id}"}`, token: "{thread.id}"},
		{name: "misspelled", values: `{"name":"{space.rot}"}`, token: "{space.rot}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, "")
			subject.Seed = []extkit.HarnessAction{{ID: "sample.make", Values: json.RawMessage(tt.values), Origin: extkit.OriginUser}}
			err := session.OffOn(ctx, subject)
			require.ErrorIs(t, err, extkit.ErrUnknownToken)
			require.ErrorContains(t, err, tt.token)
		})
	}
}

func TestSeedCreatesRepos(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Repos = []string{"alpha", "nested/beta"}
	require.NoError(t, session.OffOn(ctx, subject))
	world := readWorld(t, session)
	root := world.Roots[world.Spaces[0]]
	for _, repo := range subject.Repos {
		out, err := exec.CommandContext(ctx, "git", "-C", filepath.Join(root, repo), "rev-list", "--count", "HEAD").Output()
		require.NoError(t, err)
		require.Equal(t, "1\n", string(out))
	}
}

func TestSeedRefusesEscapingRepo(t *testing.T) {
	for _, repo := range []string{"../outside", "/abs/path", "a/../../out"} {
		t.Run(repo, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, "")
			subject.Repos = []string{repo}
			require.ErrorIs(t, session.OffOn(ctx, subject), extkit.ErrRepoEscape)
		})
	}
}

func TestSeedRebindsFolderID(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Seed = []extkit.HarnessAction{
		{ID: "sample.make", Values: json.RawMessage(`{"name":"first"}`), Origin: extkit.OriginUser},
		{ID: "sample.make", Values: json.RawMessage(`{"name":"{folder.id}"}`), Origin: extkit.OriginUser},
	}
	require.NoError(t, session.OffOn(ctx, subject))
	require.Contains(t, ownerKeys(readWorld(t, session)), "board-f2")
}

func TestSeedSubmitsFooterThroughThreadCreate(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Seed = []extkit.HarnessAction{
		{ID: "sample.submit", Values: json.RawMessage(`{"name":"first"}`), Origin: extkit.OriginUser, Footer: true},
		{ID: "sample.make", Values: json.RawMessage(`{"name":"{folder.thread}"}`), Origin: extkit.OriginUser},
	}
	require.NoError(t, session.OffOn(ctx, subject))
	require.Contains(t, ownerKeys(readWorld(t, session)), "board-first")
}

func TestSeedRefusesFooterThatIsNotASubmit(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Seed = []extkit.HarnessAction{{ID: "sample.make", Origin: extkit.OriginUser, Footer: true}}
	require.Error(t, session.OffOn(ctx, subject))
}

func TestSeedRefusesUnboundFolderTokens(t *testing.T) {
	tests := []struct {
		name  string
		token string
		prior []extkit.HarnessAction
	}{
		{name: "before the first seed", token: "{folder.id}"},
		{name: "folder without a thread", token: "{folder.thread}", prior: []extkit.HarnessAction{{ID: "sample.noop", Origin: extkit.OriginUser}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, "")
			subject.Seed = append(tt.prior, extkit.HarnessAction{ID: "sample.make", Values: json.RawMessage(`{"name":"` + tt.token + `"}`), Origin: extkit.OriginUser})
			err := session.OffOn(ctx, subject)
			require.ErrorIs(t, err, extkit.ErrUnknownToken)
			require.ErrorContains(t, err, tt.token)
		})
	}
}

func TestBundledSubject(t *testing.T) {
	bundled := samplePackage(t, "1.0.0")
	tests := []struct {
		name    string
		offered string
		wantErr []string
	}{
		{name: "same version and digest", offered: bundled},
		{name: "other version", offered: samplePackage(t, "1.1.0"), wantErr: []string{"installed version 1.0.0", "package version 1.1.0"}},
		{name: "other digest", offered: storagePackage(t, "1.0.0", 1), wantErr: []string{"installed version 1.0.0", "package version 1.0.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, bundledBug+bundled)
			subject.ID, subject.Package, subject.Version, subject.Actions = "git", tt.offered, packageVersion(t, tt.offered), nil
			requireBundledOutcome(t, session.Rerun(ctx, subject), tt.wantErr)
		})
	}
}

func requireBundledOutcome(
	t *testing.T,
	err error,
	wantErr []string,
) {
	t.Helper()
	if wantErr == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, extkit.ErrBundledMismatch)
	for _, text := range wantErr {
		require.ErrorContains(t, err, text)
	}
}

func packageVersion(
	t *testing.T,
	path string,
) string {
	t.Helper()
	subject, err := extkit.LoadSubject(path)
	require.NoError(t, err)
	return subject.Version
}

func TestSeedResolvesFolderIDInFolderField(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Seed = []extkit.HarnessAction{
		{ID: "sample.make", Values: json.RawMessage(`{"name":"first"}`), Origin: extkit.OriginUser},
		{ID: "sample.noop", FolderID: "{folder.id}", Origin: extkit.OriginUser},
	}
	require.NoError(t, session.OffOn(ctx, subject))
}

func TestSeedRefusesUnboundFolderField(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Seed = []extkit.HarnessAction{{ID: "sample.noop", FolderID: "{folder.id}", Origin: extkit.OriginUser}}
	err := session.OffOn(ctx, subject)
	require.ErrorIs(t, err, extkit.ErrUnknownToken)
	require.ErrorContains(t, err, "{folder.id}")
}
