//go:build integration

package tests

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/stream"
)

func (c turnChat) feedRows(t *testing.T) []stream.Frame {
	t.Helper()
	return chatRows(t, c.h, c.chatID)
}

func chatRows(t *testing.T, h *harness, chatID string) []stream.Frame {
	t.Helper()
	h.app.Repositories.QuiesceReactors(t.Context())
	feed := dialFeed(t, h, chatID, 0)
	var rows []stream.Frame
	for f := nextFeedFrame(t, feed); f.T != stream.FrameSynced; f = nextFeedFrame(t, feed) {
		rows = append(rows, f)
	}
	return rows
}

func ledgerRows(t *testing.T, h *harness, chatID string) []ledger.Row {
	t.Helper()
	frames := chatRows(t, h, chatID)
	rows := make([]ledger.Row, 0, len(frames))
	for _, f := range frames {
		rows = append(rows, *f.Row)
	}
	return rows
}

func chatState(t *testing.T, h *harness, chatID string) ledger.State {
	t.Helper()
	st := ledger.State{ChatID: chatID}
	for _, r := range ledgerRows(t, h, chatID) {
		st.Apply(r)
	}
	return st
}

func seqOf[B any](t *testing.T, rows []stream.Frame, kind ledger.Kind, keep func(B) bool) int64 {
	t.Helper()
	for _, f := range rows {
		var b B
		if f.Row.Kind == kind && json.Unmarshal(f.Row.Body, &b) == nil && keep(b) {
			return f.Row.Seq
		}
	}
	require.Failf(t, "no such row", "no %s row matched", kind)
	return 0
}

func rowsOf[B any](t *testing.T, rows []stream.Frame, kind ledger.Kind, keep func(B) bool) []B {
	t.Helper()
	var out []B
	for _, f := range rows {
		if f.Row.Kind != kind {
			continue
		}
		var b B
		require.NoError(t, json.Unmarshal(f.Row.Body, &b))
		if keep(b) {
			out = append(out, b)
		}
	}
	return out
}

func settledAs(t *testing.T, rows []stream.Frame, requestID string) []ledger.PromptSettled {
	t.Helper()
	return rowsOf(t, rows, ledger.KindPromptSettled, func(b ledger.PromptSettled) bool { return b.RequestID == requestID })
}

func readInterruptions(t *testing.T, h *harness, _ importedRepo, chatID string) []ledger.Marker {
	t.Helper()
	return rowsOf(t, chatRows(t, h, chatID), ledger.KindMarker, func(ledger.Marker) bool { return true })
}

func compacting(t *testing.T, h *harness, chatID string) bool {
	t.Helper()
	open, _ := chatState(t, h, chatID).Compaction()
	return open
}
