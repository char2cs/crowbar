package daemon

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

const (
	ownerID       = "sample"
	envelopeOK    = `{"success":true,"data":`
	envelopeClose = `}`
	stateMode     = 0o600
)

type fake struct {
	mu    sync.Mutex
	home  string
	bug   string
	armed string
	world model.State
}

func (e *fake) load() {
	raw, err := os.ReadFile(filepath.Join(e.home, model.StateFile))
	if err == nil {
		logFailure(json.Unmarshal(raw, &e.world))
	}
	if e.world.Keys == nil {
		e.world.Keys = map[string]string{}
	}
	if e.world.Roots == nil {
		e.world.Roots = map[string]string{}
	}
}

func (e *fake) bundle() {
	path, bundled := strings.CutPrefix(e.bug, model.BundledBug)
	if !bundled {
		return
	}
	version, digest, readable := readPackage(path)
	if !readable {
		os.Exit(1)
	}
	e.world.Installed, e.world.Version, e.world.Digest = true, version, digest
}

func (e *fake) treeOwner() string {
	if e.bug == model.ForeignBug {
		return "someone-else"
	}
	return ownerID
}

func (e *fake) listedID() string {
	if strings.HasPrefix(e.bug, model.BundledBug) {
		return "git"
	}
	return ownerID
}

func (e *fake) commit(
	fact string,
) {
	raw, err := json.Marshal(e.world)
	logFailure(err)
	tmp := filepath.Join(e.home, model.StateFile+".tmp")
	logFailure(os.WriteFile(tmp, raw, stateMode))
	logFailure(os.Rename(tmp, filepath.Join(e.home, model.StateFile)))
	if fact != "" && e.armed == fact {
		os.Exit(engine.KillExitCode)
	}
}

func (e *fake) boot() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reconcile()
	e.deliver()
}

func (e *fake) reconcile() {
	if e.world.Installed {
		e.reclaim()
		return
	}
	e.detachOwned()
}

func (e *fake) nextID(
	prefix string,
) string {
	e.world.Seq++
	return prefix + strconv.Itoa(e.world.Seq)
}

func (e *fake) upsertFolder(
	spaceID string,
	key string,
) string {
	for _, existing := range e.world.Folders {
		sameKey := existing.Space == spaceID && existing.OwnerKey == key
		if sameKey && e.bug != model.DupBug {
			return existing.ID
		}
	}
	made := model.FolderRow{ID: e.nextID("f"), Space: spaceID, OwnerKey: key}
	e.world.Folders = append(e.world.Folders, made)
	e.commit("folder.created")
	return made.ID
}

func (e *fake) emit(
	event string,
	spaceID string,
	thread string,
) {
	e.world.Emitted = append(e.world.Emitted, event)
	e.world.Pending = append(e.world.Pending, model.PendingRow{Event: event, Space: spaceID, Thread: thread})
	e.commit(event)
	e.deliver()
}

func (e *fake) deliver() {
	for len(e.world.Pending) > 0 {
		next := e.world.Pending[0]
		if e.world.Installed && e.world.Enabled {
			e.handle(next)
		}
		e.world.Pending = e.world.Pending[1:]
		e.commit("")
	}
}

func (e *fake) handle(
	pending model.PendingRow,
) {
	if pending.Event == "space.opened" {
		e.upsertFolder(pending.Space, "home")
		return
	}
	e.upsertFolder(pending.Space, "notes-"+pending.Thread)
}

func (e *fake) holdsThread(
	owned model.FolderRow,
) bool {
	return slices.ContainsFunc(e.world.Threads, func(held model.ThreadRow) bool { return held.Folder == owned.ID })
}

func (e *fake) detachOwned() {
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

func (e *fake) attach(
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

func (e *fake) reclaim() {
	for index := range e.world.Folders {
		if !e.world.Folders[index].Detached {
			continue
		}
		e.attach(index)
		e.commit("folder.changed")
	}
}

func (e *fake) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", e.reply(`{"status":"ok"}`))
	mux.HandleFunc("POST /testhooks/exit", e.arm)
	mux.HandleFunc("DELETE /testhooks/exit", e.disarm)
	mux.HandleFunc("GET /testhooks/rest", e.rest)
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

func (e *fake) reply(
	data string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		write(w, []byte(envelopeOK+data+envelopeClose))
	}
}

func (e *fake) locked(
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

func (e *fake) send(
	w http.ResponseWriter,
	value any,
) {
	raw, err := json.Marshal(value)
	logFailure(err)
	e.reply(string(raw))(w, nil)
}

func (e *fake) refuse(
	w http.ResponseWriter,
	status int,
) {
	w.WriteHeader(status)
	write(w, []byte(`{"success":false,"code":"refused","error":"refused"}`))
}

func (e *fake) arm(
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

func (e *fake) disarm(
	w http.ResponseWriter,
	_ *http.Request,
) {
	if e.bug == model.LateKillBug {
		os.Exit(engine.KillExitCode)
	}
	e.mu.Lock()
	e.armed = ""
	e.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (e *fake) rest(
	w http.ResponseWriter,
	_ *http.Request,
) {
	w.WriteHeader(http.StatusNoContent)
}

func (e *fake) state() string {
	if e.world.Enabled {
		return "on"
	}
	return "off"
}

func (e *fake) list(
	w http.ResponseWriter,
	_ *http.Request,
) {
	held := []map[string]string{}
	if e.world.Installed {
		held = append(held, map[string]string{"id": e.listedID(), "version": e.world.Version, "state": e.state(), "digest": e.world.Digest})
	}
	e.send(w, map[string]any{"extensions": held})
}

func New(
	home string,
	bug string,
) Daemon {
	return &fake{home: home, bug: bug}
}

func (e *fake) Boot() {
	e.load()
	e.bundle()
	e.boot()
}

func (e *fake) Routes() http.Handler {
	return e.routes()
}

func (e *fake) Shutdown() {
	if e.bug != model.ShutdownBug {
		return
	}
	e.mu.Lock()
	e.commit(e.armed)
}

func write(
	w http.ResponseWriter,
	raw []byte,
) {
	_, err := w.Write(raw)
	logFailure(err)
}

func logFailure(
	err error,
) {
	if err != nil {
		slog.Error("fake engine", "error", err)
	}
}
