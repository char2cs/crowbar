package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
)

const (
	stateAccepted  = "accepted"
	stateRunning   = "running"
	stateSucceeded = "succeeded"
	stateFailed    = "failed"
	flakyRefusals  = 2
)

func (e *fake) install(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Path string }
	logFailure(json.NewDecoder(r.Body).Decode(&body))
	version, digest, readable := readPackage(body.Path)
	if !readable || e.listedID() != ownerID {
		e.refuse(w, http.StatusBadRequest)
		return
	}
	e.world.Installed, e.world.Version, e.world.Digest = true, version, digest
	e.commit("extension.changed")
	e.reclaim()
	e.send(w, install.Record{ID: ownerID, Version: e.world.Version, State: e.state()})
}

func (e *fake) uninstall(
	w http.ResponseWriter,
	_ *http.Request,
) {
	if e.world.Enabled {
		e.refuse(w, http.StatusConflict)
		return
	}
	e.world.Installed = false
	e.commit("extension.changed")
	e.detachOwned()
	e.send(w, install.Record{ID: ownerID, State: "removed"})
}

func (e *fake) power(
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

func (e *fake) spaces(
	w http.ResponseWriter,
	_ *http.Request,
) {
	listed := []map[string]string{}
	for _, id := range e.world.Spaces {
		listed = append(listed, map[string]string{"id": id})
	}
	e.send(w, listed)
}

func (e *fake) openSpace(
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

func (e *fake) closeSpace(
	w http.ResponseWriter,
	r *http.Request,
) {
	if e.bug == model.RefuseDeleteBug {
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

func (e *fake) operationFrames() (
	frames []string,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	final := stateSucceeded
	switch e.bug {
	case model.FailDeleteBug:
		final = stateFailed
	case model.StuckDeleteBug:
		final = ""
	}
	for _, id := range e.world.Deletions {
		if e.bug == model.SlowDeleteBug || e.bug == model.StuckDeleteBug {
			frames = append(frames, operationFrame(id, stateRunning))
		}
		if e.bug == model.GoneDeleteBug {
			frames = append(frames, fmt.Sprintf(`{"t":"entity","kind":"operation","id":%q,"gone":true}`, id))
			continue
		}
		if final != "" {
			frames = append(frames, operationFrame(id, final))
		}
	}
	return frames
}

func (e *fake) tree(
	w http.ResponseWriter,
	r *http.Request,
) {
	spaceID := r.PathValue("space")
	folders, threads := []map[string]any{}, []map[string]string{}
	for _, owned := range e.world.Folders {
		if owned.Space == spaceID {
			folders = append(folders, map[string]any{
				"id": owned.ID, "owner": e.treeOwner(), "ownerKey": owned.OwnerKey,
				"detached": owned.Detached, "state": map[string]string{"kind": "ready"},
			})
		}
	}
	for _, held := range e.world.Threads {
		if held.Space == spaceID {
			threads = append(threads, map[string]string{"thread": held.ID, "folderId": held.Folder})
		}
	}
	e.send(w, map[string]any{"folders": folders, "threads": threads})
}

func (e *fake) createThread(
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
	logFailure(json.NewDecoder(r.Body).Decode(&body))
	if body.ID != "" && e.holds(body.ID) {
		e.send(w, map[string]string{"id": body.ID})
		return
	}
	spaceID := r.PathValue("space")
	for _, footer := range body.Footers {
		if footer.Submit != "sample.submit" {
			e.refuse(w, http.StatusBadRequest)
			return
		}
		body.Folder = e.upsertFolder(spaceID, "board-"+footer.Values.Name)
	}
	made := e.addThread(spaceID, body.Folder, body.ID)
	e.send(w, map[string]string{"id": made})
}

func (e *fake) addThread(
	spaceID string,
	folder string,
	id string,
) string {
	if id == "" {
		id = e.nextID("t")
	}
	made := model.ThreadRow{ID: id, Space: spaceID, Folder: folder}
	if e.bug == model.LatePlaceBug {
		made.Folder, made.Awaits = "", folder
	}
	e.world.Threads = append(e.world.Threads, made)
	e.emit("thread.created", spaceID, made.ID)
	return made.ID
}

func (e *fake) thread(
	w http.ResponseWriter,
	r *http.Request,
) {
	index := slices.IndexFunc(e.world.Threads, func(held model.ThreadRow) bool { return held.ID == r.PathValue("thread") })
	if index < 0 {
		e.refuse(w, http.StatusNotFound)
		return
	}
	held := &e.world.Threads[index]
	state := "ready"
	if held.Awaits != "" {
		state = "pending"
		held.Folder, held.Awaits = held.Awaits, ""
	}
	e.send(w, map[string]string{"id": held.ID, "state": state})
}

func (e *fake) retry(
	w http.ResponseWriter,
	r *http.Request,
) {
	found := slices.ContainsFunc(e.world.Threads, func(held model.ThreadRow) bool { return held.ID == r.PathValue("thread") })
	if !found {
		e.refuse(w, http.StatusNotFound)
		return
	}
	e.world.Retried = append(e.world.Retried, r.PathValue("thread"))
	e.commit("")
	e.send(w, map[string]string{"id": r.PathValue("thread")})
}

func (e *fake) action(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct {
		ID       string
		Values   struct{ Name string }
		SpaceID  string
		FolderID string
	}
	logFailure(json.NewDecoder(r.Body).Decode(&body))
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
	flakyRefused := body.ID == model.FlakyAction && e.world.Refusals < flakyRefusals
	if body.ID == model.StaleAction || flakyRefused {
		e.refuseStale(w)
		return
	}
	known := body.ID == "sample.make" || body.ID == "sample.noop" || body.ID == model.FlakyAction
	if !e.world.Enabled || !known {
		e.refuse(w, http.StatusConflict)
		return
	}
	if body.ID == "sample.make" || body.ID == model.FlakyAction {
		e.make(body.SpaceID, body.Values.Name)
	}
	if key != "" {
		e.world.Keys[key] = "did-" + body.ID
	}
	e.commit("")
	e.send(w, map[string]string{"value": "did-" + body.ID})
}

func (e *fake) refuseStale(
	w http.ResponseWriter,
) {
	e.world.Refusals++
	e.commit("")
	status := http.StatusConflict
	if e.bug == model.DriftBug && e.world.Refusals > 1 {
		status = http.StatusBadRequest
	}
	e.refuse(w, status)
}

func (e *fake) make(
	spaceID string,
	name string,
) {
	folder := e.upsertFolder(spaceID, "board-"+name)
	if e.holdsThread(model.FolderRow{ID: folder}) && e.bug != "nokey" {
		return
	}
	e.addThread(spaceID, folder, "")
}
