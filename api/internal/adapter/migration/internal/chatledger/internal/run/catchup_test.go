package run_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/run"
	turnpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	fixturepkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func later() legacychat.Chat {
	turn := func(
		id string,
		role string,
		seq int64,
		order int64,
		start time.Time,
		end *time.Time,
		text string,
	) turnpkg.Turn {
		return turnpkg.Turn{
			ID: id, ChatID: "chat-a", Role: role, ProviderID: "claude", RunnerID: "run-9", SessionID: "S-old",
			Text: text, Seq: seq, DisplayOrder: order, StartedAt: start, EndedAt: end,
		}
	}
	return legacychat.Chat{ChatID: "chat-a", Turns: []turnpkg.Turn{
		turn("u-late", convert.RoleUser, 98, 5, fixture.At(12, 0, 0), nil, "typed on the older build"),
		turn("msg-late", convert.RoleAssistant, 99, 5, fixture.At(12, 1, 0), fixture.Ptr(fixture.At(12, 1, 30)), "answered on the older build"),
	}}
}

func both() legacychat.Chat {
	all := fixture.ChatA()
	all.Turns = append(all.Turns, later().Turns...)
	return all
}

func TestBoot_TurnsAnOlderBuildAddedToAConvertedChatAreImported(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	fixture.WriteLegacy(t, h, later())

	fixture.Boot(t, h)

	assert.Equal(t, fixture.Convert(t, both(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"))
	before := testutil.TreeSnapshot(t, h)
	fixture.Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestBoot_ACatchUpThatLandedUnnotedIsNotImportedTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	fixture.WriteLegacy(t, h, later())
	want := fixture.Convert(t, both(), fixture.Nobody).Rows
	head := int64(len(fixture.Held(t, h, "chat-a")))
	require.NoError(t, run.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		return s.ImportAfter(context.Background(), "chat-a", head, want[head:])
	}))

	fixture.Boot(t, h)

	assert.Equal(t, want, fixture.Held(t, h, "chat-a"))
}

func TestBoot_AChatBothBuildsAddedToKeepsItsLedgerAndIsRecordedOnce(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	marker, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Stopped})
	require.NoError(t, err)
	fixture.AppendTo(t, h, "chat-a", marker)
	rows := fixture.Held(t, h, "chat-a")
	fixture.WriteLegacy(t, h, later())
	log, warned := fixture.Capture(testutil.AtLeast(slog.LevelWarn))

	require.NoError(t, fixture.BootLogging(t, h, log))

	assert.Equal(t, rows, fixture.Held(t, h, "chat-a"))
	require.Len(t, *warned, 1)
	attrs := testutil.Attrs((*warned)[0])
	assert.Equal(t, "chat-a", attrs["chat_id"].String())
	assert.Equal(t, fixture.Records(both()), attrs["legacy_records"].Int64())
	before := testutil.TreeSnapshot(t, h)
	require.NoError(t, fixture.BootLogging(t, h, log))
	assert.Len(t, *warned, 1, "the same loss is warned of once")
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestBoot_AChatAnOlderBuildDeletedKeepsItsLedger(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA(), fixture.ChatB())
	fixture.Boot(t, h)
	rows := fixture.Held(t, h, "chat-b")
	conn := fixture.Writable(t, filepath.Join(h.Store(), legacydb.ActivityDB))
	for _, table := range []string{"agent_turns", "agent_tool_calls", "agent_subagents", "agent_interruptions", "agent_choices"} {
		_, err := conn.ExecContext(t.Context(), "DELETE FROM "+table+" WHERE chat_id = 'chat-b'")
		require.NoError(t, err)
	}
	require.NoError(t, conn.Close())
	runner := fixture.Writable(t, filepath.Join(fixturepkg.StoreDir(t, h), legacydb.RunnerDB))
	_, err := runner.ExecContext(t.Context(), "DELETE FROM agent_chat_conversations WHERE chat_id = 'chat-b'")
	require.NoError(t, err)
	require.NoError(t, runner.Close())

	fixture.Boot(t, h)

	assert.Equal(t, rows, fixture.Held(t, h, "chat-b"))
	assert.Equal(t, fixture.Convert(t, fixture.ChatA(), fixture.Nobody).Rows, fixture.Held(t, h, "chat-a"))
}

func TestBoot_TurnsInLegacyFilesWrittenAfreshAreImportedAfterTheChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.WriteLegacy(t, h, fixture.ChatA())
	fixture.Boot(t, h)
	rows := fixture.Held(t, h, "chat-a")
	for _, db := range []string{filepath.Join(h.Store(), legacydb.ActivityDB), filepath.Join(fixturepkg.StoreDir(t, h), legacydb.RunnerDB)} {
		require.NoError(t, os.Remove(db))
	}
	require.NoError(t, os.RemoveAll(filepath.Join(h.Root(), "chats")))
	fixture.WriteLegacy(t, h, later())

	fixture.Boot(t, h)

	got := fixture.Held(t, h, "chat-a")
	require.Greater(t, len(got), len(rows))
	assert.Equal(t, rows, got[:len(rows)], "the chat's rows are kept as they were")
	added := fixture.Convert(t, later(), fixture.Nobody).Rows
	require.Len(t, got[len(rows):], len(added))
	for i, r := range got[len(rows):] {
		assert.Equal(t, added[i].Kind, r.Kind)
		assert.Equal(t, added[i].Body, r.Body)
	}
	before := testutil.TreeSnapshot(t, h)
	fixture.Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}
