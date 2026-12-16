package killwrite_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

const (
	stateFile    = "daemon.json"
	killedStatus = 137
	crashStatus  = 3
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		serveDaemon(strings.Split(os.Getenv(script.EnvScript), ","))
		syscall.Exit(0)
	}
	os.Exit(m.Run())
}

type daemonFolder struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	OwnerKey string `json:"ownerKey"`
	Detached bool   `json:"detached"`
	State    struct {
		Kind string `json:"kind"`
	} `json:"state"`
}

type daemonThread struct {
	Thread string `json:"thread"`
	Folder string `json:"folderId"`
}

type daemonRecord struct {
	ID    string `json:"id"`
	Phase string `json:"phase"`
}

type daemonSpace struct {
	ID      string         `json:"id"`
	Folders []daemonFolder `json:"folders"`
	Threads []daemonThread `json:"threads"`
	Records []daemonRecord `json:"records"`
}

type daemonExtension struct {
	ID      string `json:"id"`
	Desired string `json:"desired"`
	Version string `json:"version"`
}

type daemonState struct {
	Spaces     []*daemonSpace    `json:"spaces"`
	Extensions []daemonExtension `json:"extensions"`
	Serial     int               `json:"serial"`
}

type daemon struct {
	mu    sync.Mutex
	flags []string
	state daemonState
	armed int
	count int
}

func (d *daemon) has(flag string) bool {
	return slices.Contains(d.flags, flag)
}

func (d *daemon) commit() {
	d.count++
	if d.armed > 0 && d.count == d.armed && !(d.has("skip1") && d.armed == 1) {
		d.die()
	}
	data, _ := json.Marshal(d.state)
	_ = os.WriteFile(stateFile, data, 0o600)
}

func (d *daemon) die() {
	if d.has("crash") {
		syscall.Exit(crashStatus)
	}
	if d.has("sigkill") {
		_ = syscall.Kill(syscall.Getpid(), syscall.SIGKILL)
	}
	syscall.Exit(killedStatus)
}

func (d *daemon) space(id string) *daemonSpace {
	for _, held := range d.state.Spaces {
		if held.ID == id {
			return held
		}
	}
	return nil
}

func (d *daemon) next(prefix string) string {
	d.state.Serial++
	return prefix + strconv.Itoa(d.state.Serial)
}

func reply(w http.ResponseWriter, data any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func decode(r *http.Request) map[string]any {
	body := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	return body
}

func text(body map[string]any, key string) string {
	value, _ := body[key].(string)
	return value
}

func serveDaemon(flags []string) {
	block := make(chan os.Signal, 1)
	signal.Notify(block, syscall.SIGTERM)
	d := &daemon{flags: flags}
	if data, err := os.ReadFile(stateFile); err == nil {
		_ = json.Unmarshal(data, &d.state)
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", filepath.Join(os.TempDir(), fmt.Sprintf("kw-%d", os.Getpid())))
	if err != nil {
		syscall.Exit(6)
	}
	server := &http.Server{Handler: d.routes(), ReadHeaderTimeout: time.Second}
	go func() { _ = server.Serve(listener) }()
	fmt.Printf("crowbar: ready address=unix://%s\n", listener.Addr().String())
	<-block
	_ = server.Close()
	_ = os.Remove(listener.Addr().String())
}

func (d *daemon) locked(handler func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		handler(w, r)
	}
}

func (d *daemon) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, _ *http.Request) { reply(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /testhooks/exit", d.locked(d.arm))
	mux.HandleFunc("GET /v1/operations", d.locked(func(w http.ResponseWriter, _ *http.Request) { reply(w, []any{}) }))
	d.spaceRoutes(mux)
	d.threadRoutes(mux)
	d.extensionRoutes(mux)
	return mux
}

func (d *daemon) arm(w http.ResponseWriter, r *http.Request) {
	d.armed, d.count = int(decodeNumber(decode(r), "commit")), 0
	reply(w, map[string]bool{"armed": true})
}

func decodeNumber(body map[string]any, key string) float64 {
	value, _ := body[key].(float64)
	return value
}

func (d *daemon) spaceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces", d.locked(func(w http.ResponseWriter, _ *http.Request) {
		listed := []map[string]string{}
		for _, held := range d.state.Spaces {
			listed = append(listed, map[string]string{"id": held.ID})
		}
		reply(w, listed)
	}))
	mux.HandleFunc("POST /v1/spaces", d.locked(func(w http.ResponseWriter, _ *http.Request) {
		created := &daemonSpace{ID: d.next("space-")}
		d.state.Spaces = append(d.state.Spaces, created)
		for _, ext := range d.state.Extensions {
			created.Folders = append(created.Folders, extensionFolder(ext.ID, created.ID))
		}
		d.commit()
		reply(w, map[string]string{"id": created.ID})
	}))
	mux.HandleFunc("DELETE /v1/spaces/{id}", d.locked(d.deleteSpace))
	mux.HandleFunc("GET /v1/spaces/{id}/tree", d.locked(func(w http.ResponseWriter, r *http.Request) {
		if d.has("badtree") {
			http.Error(w, "broken", http.StatusInternalServerError)
			return
		}
		held := d.space(r.PathValue("id"))
		reply(w, map[string]any{"folders": held.Folders, "threads": held.Threads})
	}))
	mux.HandleFunc("POST /v1/spaces/{id}/folders", d.locked(func(w http.ResponseWriter, r *http.Request) {
		held := d.space(r.PathValue("id"))
		held.Folders = append(held.Folders, daemonFolder{ID: text(decode(r), "id")})
		d.commit()
		reply(w, map[string]bool{"ok": true})
	}))
}

func (d *daemon) deleteSpace(w http.ResponseWriter, r *http.Request) {
	held := d.space(r.PathValue("id"))
	if d.has("torn") {
		held.Threads, held.Records = nil, nil
		d.commit()
	}
	d.state.Spaces = slices.DeleteFunc(d.state.Spaces, func(candidate *daemonSpace) bool { return candidate == held })
	d.commit()
	if d.has("twice") {
		d.commit()
	}
	reply(w, map[string]bool{"ok": true})
}

func extensionFolder(ext string, space string) daemonFolder {
	return daemonFolder{ID: ext + "-" + space, Owner: ext, OwnerKey: space}
}

func (d *daemon) threadRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{id}/threads", d.locked(func(w http.ResponseWriter, r *http.Request) {
		reply(w, d.space(r.PathValue("id")).Records)
	}))
	mux.HandleFunc("POST /v1/spaces/{id}/threads", d.locked(func(w http.ResponseWriter, r *http.Request) {
		body := decode(r)
		d.addThread(d.space(r.PathValue("id")), text(body, "id"), text(body, "folder"))
		d.commit()
		reply(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("DELETE /v1/spaces/{id}/threads/{thread}", d.locked(d.deleteThread))
	mux.HandleFunc("PATCH /v1/spaces/{id}/threads/{thread}/placement", d.locked(d.moveThread))
	mux.HandleFunc("POST /v1/spaces/{id}/threads/{thread}/prompts", d.locked(func(w http.ResponseWriter, r *http.Request) {
		held := d.space(r.PathValue("id"))
		held.Folders = append(held.Folders, d.worktree())
		d.commit()
		reply(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("POST /v1/ext/git/action", d.locked(d.action))
}

func (d *daemon) addThread(held *daemonSpace, id string, folder string) {
	phase := "dormant"
	if d.has("live") {
		phase = "live"
	}
	held.Threads = append(held.Threads, daemonThread{Thread: id, Folder: folder})
	held.Records = append(held.Records, daemonRecord{ID: id, Phase: phase})
}

func (d *daemon) worktree() daemonFolder {
	id := d.next("wt-")
	return daemonFolder{ID: id, Owner: "git", OwnerKey: id}
}

func (d *daemon) deleteThread(w http.ResponseWriter, r *http.Request) {
	held, id := d.space(r.PathValue("id")), r.PathValue("thread")
	held.Threads = slices.DeleteFunc(held.Threads, func(candidate daemonThread) bool { return candidate.Thread == id })
	if d.has("torn") {
		d.commit()
	}
	held.Records = slices.DeleteFunc(held.Records, func(candidate daemonRecord) bool { return candidate.ID == id })
	d.commit()
	reply(w, map[string][]string{"takenChatIds": {}})
}

func (d *daemon) moveThread(w http.ResponseWriter, r *http.Request) {
	held, id := d.space(r.PathValue("id")), r.PathValue("thread")
	target := text(decode(r), "parentId")
	if d.has("torn") {
		held.Threads = slices.DeleteFunc(held.Threads, func(candidate daemonThread) bool { return candidate.Thread == id })
		d.commit()
		held.Threads = append(held.Threads, daemonThread{Thread: id, Folder: target})
	}
	for index := range held.Threads {
		if held.Threads[index].Thread == id {
			held.Threads[index].Folder = target
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) action(w http.ResponseWriter, r *http.Request) {
	if d.has("refuse") {
		http.Error(w, "refused", http.StatusConflict)
		return
	}
	body := decode(r)
	held := d.space(text(body, "spaceId"))
	folder := text(body, "folderId")
	switch text(body, "id") {
	case "git.add-repo":
		if !d.has("norepo") {
			held.Folders = append(held.Folders, daemonFolder{ID: "repo", Owner: "git", OwnerKey: "repo"})
		}
	case "git.new-thread":
		made := d.worktree()
		held.Folders = append(held.Folders, made)
		if !d.has("nothread") {
			d.addThread(held, d.next("th-"), made.ID)
		}
	case "git.remove-done":
		d.dropFolders(held, func(candidate daemonFolder) bool { return candidate.Owner == "git" })
	case "git.discard-done":
		d.dropFolders(held, func(candidate daemonFolder) bool { return candidate.ID == folder })
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) dropFolders(held *daemonSpace, gone func(daemonFolder) bool) {
	dropped := map[string]bool{}
	for _, candidate := range held.Folders {
		dropped[candidate.ID] = gone(candidate)
	}
	held.Folders = slices.DeleteFunc(held.Folders, func(candidate daemonFolder) bool { return dropped[candidate.ID] })
	kept := held.Threads[:0]
	for _, placed := range held.Threads {
		if dropped[placed.Folder] {
			held.Records = slices.DeleteFunc(held.Records, func(candidate daemonRecord) bool { return candidate.ID == placed.Thread })
			continue
		}
		kept = append(kept, placed)
	}
	held.Threads = kept
}

func (d *daemon) extensionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/extensions", d.locked(func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]any{"extensions": d.state.Extensions})
	}))
	mux.HandleFunc("POST /v1/extensions", d.locked(d.install))
	mux.HandleFunc("POST /v1/extensions/{id}/enable", d.locked(func(w http.ResponseWriter, r *http.Request) { d.setDesired(w, r, "enabled") }))
	mux.HandleFunc("POST /v1/extensions/{id}/disable", d.locked(func(w http.ResponseWriter, r *http.Request) { d.setDesired(w, r, "disabled") }))
	mux.HandleFunc("DELETE /v1/extensions/{id}", d.locked(d.uninstall))
}

func (d *daemon) install(w http.ResponseWriter, r *http.Request) {
	id, version, _ := strings.Cut(text(decode(r), "path"), "@")
	index := slices.IndexFunc(d.state.Extensions, func(candidate daemonExtension) bool { return candidate.ID == id })
	if index >= 0 {
		d.state.Extensions[index].Version = version
		d.commit()
		reply(w, map[string]bool{"ok": true})
		return
	}
	d.state.Extensions = append(d.state.Extensions, daemonExtension{ID: id, Desired: "enabled", Version: version})
	for _, held := range d.state.Spaces {
		if !d.has("nofolder") {
			held.Folders = append(held.Folders, extensionFolder(id, held.ID))
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) setDesired(w http.ResponseWriter, r *http.Request, desired string) {
	for index := range d.state.Extensions {
		if d.state.Extensions[index].ID == r.PathValue("id") {
			d.state.Extensions[index].Desired = desired
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) uninstall(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d.state.Extensions = slices.DeleteFunc(d.state.Extensions, func(candidate daemonExtension) bool { return candidate.ID == id })
	for _, held := range d.state.Spaces {
		for index := range held.Folders {
			if held.Folders[index].Owner == id {
				held.Folders[index].Detached = true
			}
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func fakeConfig(
	t *testing.T,
	flags ...string,
) killwrite.Config {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	return killwrite.Config{
		Binary:          engine.Binary{Path: exe},
		BranchOutScript: strings.Join(append([]string{"fake"}, flags...), ","),
		Subject:         extkit.RerunSubject{ID: "ext", Version: "1", Package: "ext@1"},
		Update:          extkit.RerunSubject{ID: "ext", Version: "2", Package: "ext@2"},
		Migrate:         extkit.RerunSubject{ID: "ext", Version: "3", Package: "ext@3"},
	}
}

func runPoint(
	t *testing.T,
	name string,
	flags ...string,
) error {
	t.Helper()
	config := fakeConfig(t, flags...)
	for _, point := range killwrite.Points(config) {
		if point.Name == name {
			return killwrite.Run(t.Context(), config, t.TempDir(), point)
		}
	}
	require.Failf(t, "no such point", "%q", name)
	return nil
}
