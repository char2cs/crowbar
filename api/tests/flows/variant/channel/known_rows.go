package channel

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const (
	entityFrame = "entity"
	syncedFrame = "synced"
)

type KnownRows interface {
	Observe(frame client.Frame) (frames []client.Frame, err error)
	Resubscribed()
}

type heardRow struct {
	T      string   `json:"t"`
	Scope  string   `json:"scope"`
	Kind   string   `json:"kind,omitempty"`
	ID     string   `json:"id,omitempty"`
	Gone   bool     `json:"gone,omitempty"`
	Unread []string `json:"unread,omitempty"`
	Data   struct {
		ProjectID string `json:"projectId"`
		RepoID    string `json:"repoId"`
	} `json:"data"`
}

type rowKey struct {
	kind string
	id   string
}

type knownRows struct {
	held     map[string]map[rowKey]string
	relisted map[string]map[rowKey]bool
}

func ownedKinds() []string {
	return []string{"workspace", "chat", "folder"}
}

func NewKnownRows() KnownRows {
	return &knownRows{held: map[string]map[rowKey]string{}, relisted: map[string]map[rowKey]bool{}}
}

func (r *knownRows) Resubscribed() {
	for scope := range r.held {
		r.relisted[scope] = map[rowKey]bool{}
	}
}

func (r *knownRows) Observe(
	frame client.Frame,
) (
	frames []client.Frame,
	err error,
) {
	var heard heardRow
	if err = json.Unmarshal(frame.Raw, &heard); err != nil {
		return nil, fmt.Errorf("observe frame: %w", err)
	}
	switch heard.T {
	case entityFrame:
		r.note(heard)
	case syncedFrame:
		if frames, err = r.settle(heard); err != nil {
			return nil, err
		}
	}
	return append(frames, frame), nil
}

func (r *knownRows) note(
	heard heardRow,
) {
	if heard.Scope == "" || heard.ID == "" {
		return
	}
	key := rowKey{kind: heard.Kind, id: heard.ID}
	if heard.Gone {
		delete(r.held[heard.Scope], key)
		return
	}
	if r.held[heard.Scope] == nil {
		r.held[heard.Scope] = map[rowKey]string{}
	}
	owner := heard.Data.RepoID
	if owner == "" {
		owner = heard.Data.ProjectID
	}
	r.held[heard.Scope][key] = owner
	if relisted := r.relisted[heard.Scope]; relisted != nil {
		relisted[key] = true
	}
}

func (r *knownRows) settle(
	heard heardRow,
) (
	gone []client.Frame,
	err error,
) {
	relisted := r.relisted[heard.Scope]
	if relisted == nil {
		return nil, nil
	}
	delete(r.relisted, heard.Scope)
	for _, key := range slices.SortedFunc(maps.Keys(r.held[heard.Scope]), compareRows) {
		unread := slices.Contains(ownedKinds(), key.kind) && slices.Contains(heard.Unread, r.held[heard.Scope][key])
		if relisted[key] || unread {
			continue
		}
		delete(r.held[heard.Scope], key)
		if r.holds(key) {
			continue
		}
		frame, frameErr := goneFrame(heard.Scope, key)
		if frameErr != nil {
			return nil, frameErr
		}
		gone = append(gone, frame)
	}
	return gone, nil
}

func (r *knownRows) holds(
	key rowKey,
) bool {
	for _, rows := range r.held {
		if _, found := rows[key]; found {
			return true
		}
	}
	return false
}

func compareRows(
	left rowKey,
	right rowKey,
) int {
	return cmp.Or(cmp.Compare(left.kind, right.kind), cmp.Compare(left.id, right.id))
}

func goneFrame(
	scope string,
	key rowKey,
) (
	frame client.Frame,
	err error,
) {
	raw, err := json.Marshal(map[string]any{"t": entityFrame, "scope": scope, "kind": key.kind, "id": key.id, "gone": true})
	if err != nil {
		return client.Frame{}, fmt.Errorf("observe frame: %w", err)
	}
	return client.ParseFrame(raw)
}
