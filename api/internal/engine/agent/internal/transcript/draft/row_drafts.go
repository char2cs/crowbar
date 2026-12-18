package draft

import (
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
)

type RowDrafts interface {
	Observe(
		chatID string,
		runnerID string,
		deltaValue delta.RowDraftDelta,
	) *ledger.FeedDelta

	Snapshot(
		chatID string,
		st ledger.State,
	) (
		frames []ledger.FeedDelta,
	)
	DropRecorded(
		chatID string,
		runnerID string,
		st ledger.State,
	)
	Unrecorded(
		chatID string,
		runnerID string,
		turnID string,
		kind string,
	) (
		texts []delta.RowDraftText,
	)
	Forget(
		chatID string,
		runnerID string,
		turnID string,
	)
	ForgetChat(
		chatID string,
	)
}

type rowDrafts struct {
	mu     sync.Mutex
	byChat map[string]map[rowDraftKey]*rowDraft
	began  int
}

func NewRowDrafts() RowDrafts {
	return &rowDrafts{byChat: map[string]map[rowDraftKey]*rowDraft{}}
}

func (r *rowDrafts) Observe(
	chatID string,
	runnerID string,
	deltaValue delta.RowDraftDelta,
) *ledger.FeedDelta {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := rowDraftKey{runnerID: runnerID, turnID: deltaValue.TurnID, scope: deltaValue.Scope, id: deltaValue.ID, kind: deltaValue.Kind}
	draft := r.draft(chatID, key)
	before := draft.join(deltaValue.Kind)
	draft.fold(deltaValue)
	after := draft.join(deltaValue.Kind)
	if deltaValue.Kind == delta.KindToolOutput {
		draft.trim()
	}
	unchanged := after == before
	if draft.numbered || unchanged {
		return nil
	}
	draft.n++
	frame := key.frame(draft.n, draft.text(deltaValue.Kind))
	if strings.HasPrefix(after, before) {
		frame.Text, frame.Replace = after[len(before):], false
	}
	return &frame
}

func (r *rowDrafts) Snapshot(
	chatID string,
	st ledger.State,
) (
	frames []ledger.FeedDelta,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, entry := range r.ordered(chatID, everyDraft) {
		streaming := !entry.draft.numbered && entry.draft.n > 0
		if streaming && !entry.key.recorded(st) {
			frames = append(frames, entry.key.frame(entry.draft.n, entry.draft.text(entry.key.kind)))
		}
	}
	return frames
}

func (r *rowDrafts) DropRecorded(
	chatID string,
	runnerID string,
	st ledger.State,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deleteWhere(chatID, func(key rowDraftKey) bool {
		return key.runnerID == runnerID && key.recorded(st)
	})
}

func (r *rowDrafts) Unrecorded(
	chatID string,
	runnerID string,
	turnID string,
	kind string,
) (
	texts []delta.RowDraftText,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	unrecorded := func(entry rowDraftEntry) bool {
		sameTurn := turnID == "" || entry.key.turnID == turnID
		return entry.key.runnerID == runnerID && entry.key.kind == kind && sameTurn && !entry.draft.numbered
	}
	for _, entry := range r.ordered(chatID, unrecorded) {
		if text := entry.draft.text(kind); text != "" {
			texts = append(texts, delta.RowDraftText{
				TurnID: entry.key.turnID, Scope: entry.key.scope, ID: entry.key.id, Text: text,
			})
		}
	}
	return texts
}

func (r *rowDrafts) Forget(
	chatID string,
	runnerID string,
	turnID string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deleteWhere(chatID, func(key rowDraftKey) bool {
		sameTurn := turnID == "" || key.turnID == turnID
		return key.runnerID == runnerID && sameTurn
	})
}

func (r *rowDrafts) ForgetChat(
	chatID string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byChat, chatID)
}

func everyDraft(
	rowDraftEntry,
) bool {
	return true
}

func (r *rowDrafts) ordered(
	chatID string,
	keep func(rowDraftEntry) bool,
) (
	entries []rowDraftEntry,
) {
	for key, draft := range r.byChat[chatID] {
		if entry := (rowDraftEntry{key: key, draft: draft}); keep(entry) {
			entries = append(entries, entry)
		}
	}
	slices.SortFunc(entries, compareDraftOrder)
	return entries
}

func compareDraftOrder(
	a rowDraftEntry,
	b rowDraftEntry,
) int {
	return a.draft.order - b.draft.order
}

func (r *rowDrafts) deleteWhere(
	chatID string,
	drop func(rowDraftKey) bool,
) {
	for key := range r.byChat[chatID] {
		if drop(key) {
			delete(r.byChat[chatID], key)
		}
	}
	if len(r.byChat[chatID]) == 0 {
		delete(r.byChat, chatID)
	}
}

func (r *rowDrafts) draft(
	chatID string,
	key rowDraftKey,
) *rowDraft {
	drafts := r.byChat[chatID]
	if drafts == nil {
		drafts = map[rowDraftKey]*rowDraft{}
		r.byChat[chatID] = drafts
	}
	draft := drafts[key]
	if draft == nil {
		r.began++
		draft = &rowDraft{parts: map[int]string{}, order: r.began}
		drafts[key] = draft
	}
	return draft
}
