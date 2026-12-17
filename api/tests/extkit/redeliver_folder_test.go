package extkit_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func (e *fakeEngine) deleteFolder(
	w http.ResponseWriter,
	r *http.Request,
) {
	index := slices.IndexFunc(e.world.Folders, func(held fakeFolder) bool { return held.ID == r.PathValue("folder") })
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

func (e *fakeEngine) removeOwned(
	w http.ResponseWriter,
	space string,
	folder string,
) {
	index := slices.IndexFunc(e.world.Folders, func(held fakeFolder) bool { return held.ID == folder })
	if index < 0 {
		e.refuse(w, http.StatusNotFound)
		return
	}
	e.dropFolder(index, space)
	e.send(w, map[string]string{"value": "did-sample.remove"})
}

func (e *fakeEngine) dropFolder(
	index int,
	space string,
) {
	e.world.Folders = slices.Delete(e.world.Folders, index, index+1)
	e.emit("folder.deleted", space, "")
}

func (e *fakeEngine) writeFile(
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

func TestRedeliverCausesEachFolderAndFileEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "an owned folder is deleted", event: "folder.deleted"},
		{name: "a file is written in the space", event: "fs.changed"},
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
