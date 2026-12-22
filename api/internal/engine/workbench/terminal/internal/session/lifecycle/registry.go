package lifecycle

import (
	"maps"
	"slices"
	"sync"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
)

type Registry struct {
	mu      sync.RWMutex
	entries map[string]*entry.Entry
	byOwner map[string]map[string]*entry.Entry
}

func NewRegistry() *Registry {
	return &Registry{
		entries: make(map[string]*entry.Entry),
		byOwner: make(map[string]map[string]*entry.Entry),
	}
}

func (r *Registry) Lookup(
	id string,
) (
	ent *entry.Entry,
	ok bool,
) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ent, ok = r.entries[id]
	return ent, ok
}

func (r *Registry) Register(
	ent *entry.Entry,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := ent.Owner.Key()
	r.entries[ent.ID] = ent
	if r.byOwner[key] == nil {
		r.byOwner[key] = make(map[string]*entry.Entry)
	}
	r.byOwner[key][ent.ID] = ent
}

func (r *Registry) Unregister(
	ent *entry.Entry,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.entries[ent.ID] != ent {
		return
	}
	key := ent.Owner.Key()
	delete(r.entries, ent.ID)
	delete(r.byOwner[key], ent.ID)
	if len(r.byOwner[key]) == 0 {
		delete(r.byOwner, key)
	}
}

func (r *Registry) Snapshot() []*entry.Entry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Collect(maps.Values(r.entries))
}

func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Collect(maps.Keys(r.entries))
}

func (r *Registry) IDsOf(
	key string,
) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Collect(maps.Keys(r.byOwner[key]))
}

func (r *Registry) ThreadEntries(
	threadID string,
) []*entry.Entry {
	if threadID == "" {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.DeleteFunc(
		slices.Collect(maps.Values(r.byOwner[threadID])),
		func(ent *entry.Entry) bool { return ent.Owner.ThreadID != threadID },
	)
}

func (r *Registry) FolderSessions(
	folderID string,
) (
	sessions []domainterminal.FolderSession,
) {
	if folderID == "" {
		return nil
	}
	for _, ent := range r.Snapshot() {
		if ent.Owner.FolderID == folderID {
			sessions = append(sessions, domainterminal.FolderSession{ID: ent.ID, ThreadID: ent.Owner.ThreadID})
		}
	}
	return sessions
}

func (r *Registry) LiveSession(
	id string,
) *session.Session {
	ent, ok := r.Lookup(id)
	if !ok {
		return nil
	}
	return ent.Live()
}
