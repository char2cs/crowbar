package conversation

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Trail struct {
	missing map[Key]struct{}
	turns   map[string]struct{}
}

func NewTrail(
	open []Key,
	turnIDs []string,
) (
	trail *Trail,
) {
	trail = &Trail{missing: map[Key]struct{}{}, turns: map[string]struct{}{}}
	for _, key := range open {
		trail.missing[key] = struct{}{}
	}
	for _, id := range turnIDs {
		trail.turns[id] = struct{}{}
	}
	return trail
}

func (t *Trail) Follow(
	r row.Row,
) {
	found := linksOf(r)
	if r.TurnID != "" {
		t.turns[r.TurnID] = struct{}{}
	}
	for _, key := range found.needs {
		t.missing[key] = struct{}{}
	}
	if !found.opens {
		return
	}
	for _, key := range found.tells {
		delete(t.missing, key)
	}
}

func (t *Trail) Wants(
	r row.Row,
) bool {
	return slices.ContainsFunc(linksOf(r).tells, func(key Key) bool {
		_, wanted := t.missing[key]
		return wanted
	})
}

func (t *Trail) Complete() bool { return len(t.missing) == 0 }

func (t *Trail) Turns() (
	ids []string,
) {
	ids = make([]string, 0, len(t.turns))
	for id := range t.turns {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
