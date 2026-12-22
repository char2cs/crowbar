package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
)

func (e *fake) deleteFolder(
	w http.ResponseWriter,
	r *http.Request,
) {
	index := slices.IndexFunc(e.world.Folders, func(held model.FolderRow) bool { return held.ID == r.PathValue("folder") })
	if index < 0 {
		e.refuse(w, http.StatusNotFound)
		return
	}
	if e.world.Folders[index].OwnerKey != "" {
		e.refuse(w, http.StatusForbidden)
		return
	}
	e.dropFolder(index, r.PathValue("space"))
	e.send(w, r.PathValue("folder"))
}

func (e *fake) removeOwned(
	w http.ResponseWriter,
	spaceID string,
	folder string,
) {
	index := slices.IndexFunc(e.world.Folders, func(held model.FolderRow) bool { return held.ID == folder })
	if index < 0 {
		e.refuse(w, http.StatusNotFound)
		return
	}
	e.dropFolder(index, spaceID)
	e.send(w, map[string]string{"value": "did-sample.remove"})
}

func (e *fake) dropFolder(
	index int,
	spaceID string,
) {
	e.world.Folders = slices.Delete(e.world.Folders, index, index+1)
	e.emit("folder.deleted", spaceID, "")
}

func (e *fake) writeFile(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Path string }
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Path == "" {
		e.refuse(w, http.StatusBadRequest)
		return
	}
	if !e.take(body.Path) {
		e.refuse(w, http.StatusConflict)
		return
	}
	e.emit("fs.changed", r.PathValue("space"), "")
	e.send(w, map[string]string{"path": body.Path})
}

const (
	chatScopePrefix = "chat:"
	operationsScope = "operations"
)

func (e *fake) routeCauses(
	mux *http.ServeMux,
) {
	mux.HandleFunc("POST /v1/spaces/{space}/threads/{thread}/rename", e.locked(e.renameThread))
	mux.HandleFunc("PATCH /v1/spaces/{space}/threads/{thread}/placement", e.locked(e.placeThread))
	mux.HandleFunc("POST /v1/spaces/{space}/folders", e.locked(e.createFolder))
	mux.HandleFunc("DELETE /v1/spaces/{space}/folders/{folder}", e.locked(e.deleteFolder))
	mux.HandleFunc("POST /v1/spaces/{space}/files", e.locked(e.writeFile))
	mux.HandleFunc("GET /v1/stream", e.openStream)
}

func (e *fake) createFolder(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ ID string }
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.ID == "" {
		e.refuse(w, http.StatusBadRequest)
		return
	}
	if !e.take(body.ID) {
		e.refuse(w, http.StatusConflict)
		return
	}
	e.send(w, map[string]string{"id": body.ID})
}

func (e *fake) take(
	key string,
) bool {
	if slices.Contains(e.world.Taken, key) {
		return false
	}
	e.world.Taken = append(e.world.Taken, key)
	e.commit("")
	return true
}

func (e *fake) renameThread(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !e.holds(r.PathValue("thread")) {
		e.refuse(w, http.StatusNotFound)
		return
	}
	e.emit("thread.changed", r.PathValue("space"), r.PathValue("thread"))
	w.WriteHeader(http.StatusNoContent)
}

func (e *fake) placeThread(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ ParentID string }
	if !e.holds(r.PathValue("thread")) || json.NewDecoder(r.Body).Decode(&body) != nil {
		e.refuse(w, http.StatusNotFound)
		return
	}
	for index := range e.world.Threads {
		if e.world.Threads[index].ID == r.PathValue("thread") {
			e.world.Threads[index].Folder = body.ParentID
		}
	}
	e.emit("thread.moved", r.PathValue("space"), r.PathValue("thread"))
	e.send(w, map[string]string{"id": r.PathValue("thread")})
}

func (e *fake) holds(
	thread string,
) bool {
	return slices.ContainsFunc(e.world.Threads, func(held model.ThreadRow) bool { return held.ID == thread })
}

func (e *fake) openStream(
	w http.ResponseWriter,
	r *http.Request,
) {
	conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { logFailure(conn.Close()) }()
	var sub map[string]string
	if conn.ReadJSON(&sub) != nil {
		return
	}
	if sub["scope"] == operationsScope {
		e.streamOperations(conn)
		return
	}
	e.viewed(sub["scope"])
	frame := `{"event":"snapshot"}`
	if e.bug == model.RefuseBug {
		frame = `{"t":"closed"}`
	}
	logFailure(conn.WriteMessage(websocket.TextMessage, []byte(frame)))
}

func (e *fake) streamOperations(
	conn *websocket.Conn,
) {
	if e.bug == model.CloseOpsBug {
		logFailure(conn.WriteMessage(websocket.TextMessage, []byte(`{"t":"closed"}`)))
		return
	}
	for _, frame := range e.operationFrames() {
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

func (e *fake) viewed(
	scope string,
) {
	thread, chat := strings.CutPrefix(scope, chatScopePrefix)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.bug == model.RefuseBug {
		return
	}
	index := slices.IndexFunc(e.world.Threads, func(held model.ThreadRow) bool { return held.ID == thread })
	if chat && index >= 0 {
		e.emit("thread.opened", e.world.Threads[index].Space, thread)
	}
}

func operationFrame(
	id string,
	state string,
) string {
	return fmt.Sprintf(`{"t":"entity","kind":"operation","id":%q,"data":{"id":%q,"state":%q}}`, id, id, state)
}
