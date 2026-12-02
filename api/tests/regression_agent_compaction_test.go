//go:build integration

package tests

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const compactableStubProviderDescriptorYAML = `id: compactablestub
events:
  session_start:
    in: session_start
    map:
      session_id: session_id
  user_prompt:
    in: user_prompt
    map:
      message: prompt
  turn_stop:
    in: turn_stop
    map:
      session_id: session_id
      message: last_assistant_message
  compact_pre:
    in: compact_pre
    map:
      session_id: session_id
      trigger: trigger
  compact_post:
    in: compact_post
    map:
      session_id: session_id
      trigger: trigger
runtime:
  transport: hooks
  hooks:
    format: json
`

func TestRegression_CompactPreAndPostAreRecordedOnTheFeed(t *testing.T) {
	h := newHarness(t)
	writeProviderDescriptor(t, h, "compactablestub", compactableStubProviderDescriptorYAML)
	imported := importWritableWorkspace(t, h)
	chatID, runnerID := createStubChat(t, h, imported, "compactablestub")

	post := func(event, payload string) {
		postHook(t, h, repoBase(imported), "compactablestub", runnerID, event, payload)
	}
	post("session_start", `{"session_id":"sess-1"}`)
	post("compact_pre", `{"session_id":"sess-1","trigger":"manual"}`)
	post("compact_post", `{"session_id":"sess-1","trigger":"manual"}`)
	post("user_prompt", `{"session_id":"sess-1","prompt":"hello"}`)

	rows := chatRows(t, h, chatID)
	marker := func(kind string) func(ledger.Marker) bool {
		return func(b ledger.Marker) bool { return b.Kind == kind }
	}
	started := seqOf(t, rows, ledger.KindMarker, marker(ledger.MarkerCompactionStarted))
	ended := seqOf(t, rows, ledger.KindMarker, marker(ledger.MarkerCompactionEnded))
	turn := seqOf(t, rows, ledger.KindTurnStarted, func(ledger.TurnStarted) bool { return true })
	assert.Less(t, started, ended)
	assert.Less(t, ended, turn, "compact_post leaves nothing wedged for the turn after it")
}

func TestRegression_CompactionOpenedInATurnEndsWithTheTurn(t *testing.T) {
	h := newHarness(t)
	writeProviderDescriptor(t, h, "compactablestub", compactableStubProviderDescriptorYAML)
	imported := importWritableWorkspace(t, h)
	chatID, runnerID := createStubChat(t, h, imported, "compactablestub")

	post := func(event, payload string) {
		postHook(t, h, repoBase(imported), "compactablestub", runnerID, event, payload)
	}
	post("session_start", `{"session_id":"sess-1"}`)
	post("user_prompt", `{"session_id":"sess-1","prompt":"hello"}`)
	post("compact_pre", `{"session_id":"sess-1","trigger":"auto"}`)
	post("turn_stop", `{"session_id":"sess-1","last_assistant_message":"done"}`)

	rows := chatRows(t, h, chatID)
	isKind := func(kind string) func(ledger.Marker) bool {
		return func(b ledger.Marker) bool { return b.Kind == kind }
	}
	started := seqOf(t, rows, ledger.KindMarker, isKind(ledger.MarkerCompactionStarted))
	ended := seqOf(t, rows, ledger.KindMarker, isKind(ledger.MarkerCompactionEnded))
	assert.Less(t, started, ended)
}

type compactionChat struct {
	h        *harness
	imported importedRepo
	chatID   string
	runnerID string
}

func newCompactionChat(t *testing.T, h *harness) compactionChat {
	t.Helper()
	writeProviderDescriptor(t, h, "compactablestub", compactableStubProviderDescriptorYAML)
	c := compactionChat{h: h, imported: importWritableWorkspace(t, h)}
	c.chatID, c.runnerID = createStubChat(t, h, c.imported, "compactablestub")
	c.post(t, "session_start", `{"session_id":"sess-1"}`)
	return c
}

func (c compactionChat) post(t *testing.T, event, payload string) {
	t.Helper()
	postHook(t, c.h, repoBase(c.imported), "compactablestub", c.runnerID, event, payload)
}

func (c compactionChat) stop(t *testing.T) {
	t.Helper()
	_ = c.h.raw(http.MethodPost, repoBase(c.imported)+"/chats/"+c.chatID+"/stop", nil, http.StatusNoContent).Body.Close()
}

func compacting(t *testing.T, h *harness, chatID string) bool {
	t.Helper()
	open, _ := chatState(t, h, chatID).Compaction()
	return open
}

func markerOf(kind string) func(ledger.Marker) bool {
	return func(b ledger.Marker) bool { return b.Kind == kind }
}

func TestRegression_ACompactionOutsideATurnEndsWhenItsRunnerExits(t *testing.T) {
	c := newCompactionChat(t, newHarness(t))
	c.post(t, "compact_pre", `{"session_id":"sess-1","trigger":"manual"}`)
	require.True(t, compacting(t, c.h, c.chatID), "precondition: the compaction is open")

	c.stop(t)

	assert.False(t, compacting(t, c.h, c.chatID), "a runner that is gone compacts nothing")
	rows := chatRows(t, c.h, c.chatID)
	ended := seqOf(t, rows, ledger.KindMarker, markerOf(ledger.MarkerCompactionEnded))
	assert.Less(t, ended, seqOf(t, rows, ledger.KindRunnerExited, func(ledger.RunnerExited) bool { return true }))

	c.post(t, "compact_pre", `{"session_id":"sess-1","trigger":"auto"}`)
	assert.False(t, compacting(t, c.h, c.chatID), "a late hook of a dead runner opens nothing")
}

func TestRegression_ACompactionOutsideATurnEndsWhenTheNextTurnStarts(t *testing.T) {
	c := newCompactionChat(t, newHarness(t))
	c.post(t, "compact_pre", `{"session_id":"sess-1","trigger":"auto"}`)

	c.post(t, "user_prompt", `{"session_id":"sess-1","prompt":"hello"}`)

	assert.False(t, compacting(t, c.h, c.chatID))
	rows := chatRows(t, c.h, c.chatID)
	ended := seqOf(t, rows, ledger.KindMarker, markerOf(ledger.MarkerCompactionEnded))
	assert.Less(t, ended, seqOf(t, rows, ledger.KindTurnStarted, func(ledger.TurnStarted) bool { return true }))
}

func TestRegression_ACompactionLeftOpenByAnEarlierDaemonEndsAtBoot(t *testing.T) {
	home := t.TempDir()
	h := newHarnessAt(t, home)
	c := newCompactionChat(t, h)
	c.stop(t)
	head := chatState(t, h, c.chatID).Head()
	h.shutdown()

	db := openSQLite(t, filepath.Join(homeAt(t, home).Store(), ledgerstore.FileName))
	store, err := ledgerstore.Open(t.Context(), db, time.Now)
	require.NoError(t, err)
	stranded, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerCompactionStarted})
	require.NoError(t, err)
	stranded.ChatID, stranded.Seq, stranded.At = c.chatID, head+1, time.Now()
	require.NoError(t, store.ImportAfter(t.Context(), c.chatID, head, []ledger.Row{stranded}))
	closeSQLite(t, db)

	h2 := newHarnessAt(t, home)
	h2.Quiesce()

	assert.False(t, compacting(t, h2, c.chatID), "no runner survives a restart, so nothing is still compacting")
}
