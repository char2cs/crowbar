package extkit_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

const (
	chatScopePrefix = "chat:"
	operationsScope = "operations"
)

func (e *fakeEngine) routeCauses(
	mux *http.ServeMux,
) {
	mux.HandleFunc("POST /v1/spaces/{space}/threads/{thread}/rename", e.locked(e.renameThread))
	mux.HandleFunc("PATCH /v1/spaces/{space}/threads/{thread}/placement", e.locked(e.placeThread))
	mux.HandleFunc("POST /v1/spaces/{space}/folders", e.locked(e.createFolder))
	mux.HandleFunc("DELETE /v1/spaces/{space}/folders/{folder}", e.locked(e.deleteFolder))
	mux.HandleFunc("POST /v1/spaces/{space}/files", e.locked(e.writeFile))
	mux.HandleFunc("GET /v1/stream", e.openStream)
}

func (e *fakeEngine) createFolder(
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

func (e *fakeEngine) take(
	key string,
) bool {
	if slices.Contains(e.world.Taken, key) {
		return false
	}
	e.world.Taken = append(e.world.Taken, key)
	e.commit("")
	return true
}

func (e *fakeEngine) renameThread(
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

func (e *fakeEngine) placeThread(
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

func (e *fakeEngine) holds(
	thread string,
) bool {
	return slices.ContainsFunc(e.world.Threads, func(held fakeThread) bool { return held.ID == thread })
}

func (e *fakeEngine) openStream(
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
	if sub["scope"] == operationsScope {
		e.streamOperations(conn)
		return
	}
	e.viewed(sub["scope"])
	frame := `{"event":"snapshot"}`
	if e.bug == refuseBug {
		frame = `{"t":"closed"}`
	}
	_ = conn.WriteMessage(websocket.TextMessage, []byte(frame))
}

func (e *fakeEngine) streamOperations(
	conn *websocket.Conn,
) {
	if e.bug == closeOpsBug {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"t":"closed"}`))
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

func (e *fakeEngine) viewed(
	scope string,
) {
	thread, chat := strings.CutPrefix(scope, chatScopePrefix)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.bug == refuseBug {
		return
	}
	index := slices.IndexFunc(e.world.Threads, func(held fakeThread) bool { return held.ID == thread })
	if chat && index >= 0 {
		e.emit("thread.opened", e.world.Threads[index].Space, thread)
	}
}

func TestRedeliverCausesEachThreadEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "created", event: "thread.created"},
		{name: "changed by a rename", event: "thread.changed"},
		{name: "moved to another folder", event: "thread.moved"},
		{name: "opened by a viewer", event: "thread.opened"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, "")
			subject.Events = []string{tt.event}
			require.NoError(t, session.Redeliver(ctx, subject))
			require.Contains(t, readWorld(t, session).Emitted, tt.event)
		})
	}
}
