package run_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func later() chat.Chat {
	said := func(
		id string,
		role string,
		seq int64,
		order int64,
		start time.Time,
		end *time.Time,
		text string,
	) turn.Turn {
		return turn.Turn{
			ID: id, ChatID: "chat-a", Role: role, ProviderID: "claude", RunnerID: "run-9", SessionID: "S-old",
			Text: text, Seq: seq, DisplayOrder: order, StartedAt: start, EndedAt: end,
		}
	}
	return chat.Chat{ChatID: "chat-a", Turns: []turn.Turn{
		said("u-late", convert.RoleUser, 98, 5, ledgercorpus.At(12, 0, 0), nil, "typed on the older build"),
		said("msg-late", convert.RoleAssistant, 99, 5, ledgercorpus.At(12, 1, 0), ledgercorpus.Ptr(ledgercorpus.At(12, 1, 30)), "answered on the older build"),
	}}
}

func both() chat.Chat {
	all := ledgercorpus.ChatA()
	all.Turns = append(all.Turns, later().Turns...)
	return all
}

func TestBoot_TurnsAnOlderBuildAddedToAConvertedChatAreImported(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA())
	Boot(t, h)
	ledgercorpus.WriteLegacy(t, h, later())

	Boot(t, h)

	assert.Equal(t, Convert(t, both(), ledgercorpus.Nobody).Rows, Held(t, h, "chat-a"))
	before := testutil.TreeSnapshot(t, h)
	Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestBoot_ACatchUpThatLandedUnnotedIsNotImportedTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA())
	Boot(t, h)
	ledgercorpus.WriteLegacy(t, h, later())
	want := Convert(t, both(), ledgercorpus.Nobody).Rows
	head := int64(len(Held(t, h, "chat-a")))
	require.NoError(t, run.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		return s.ImportAfter(context.Background(), "chat-a", head, want[head:])
	}))

	Boot(t, h)

	assert.Equal(t, want, Held(t, h, "chat-a"))
}

func TestBoot_AChatBothBuildsAddedToKeepsItsLedgerAndIsRecordedOnce(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA())
	Boot(t, h)
	marker, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Stopped})
	require.NoError(t, err)
	AppendTo(t, h, "chat-a", marker)
	rows := Held(t, h, "chat-a")
	ledgercorpus.WriteLegacy(t, h, later())
	log, warned := ledgercorpus.Capture(testutil.AtLeast(slog.LevelWarn))

	require.NoError(t, BootLogging(t, h, log))

	assert.Equal(t, rows, Held(t, h, "chat-a"))
	require.Len(t, *warned, 1)
	attrs := testutil.Attrs((*warned)[0])
	assert.Equal(t, "chat-a", attrs["chat_id"].String())
	assert.Equal(t, ledgercorpus.Records(both()), attrs["legacy_records"].Int64())
	before := testutil.TreeSnapshot(t, h)
	require.NoError(t, BootLogging(t, h, log))
	assert.Len(t, *warned, 1, "the same loss is warned of once")
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func TestBoot_AChatAnOlderBuildDeletedKeepsItsLedger(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA(), ledgercorpus.ChatB())
	Boot(t, h)
	rows := Held(t, h, "chat-b")
	conn := ledgercorpus.Writable(t, filepath.Join(h.Store(), chatdb.ActivityDB))
	for _, table := range []string{"agent_turns", "agent_tool_calls", "agent_subagents", "agent_interruptions", "agent_choices"} {
		_, err := conn.ExecContext(t.Context(), "DELETE FROM "+table+" WHERE chat_id = 'chat-b'")
		require.NoError(t, err)
	}
	require.NoError(t, conn.Close())
	runner := ledgercorpus.Writable(t, filepath.Join(viewhome.StoreDir(t, h), chatdb.RunnerDB))
	_, err := runner.ExecContext(t.Context(), "DELETE FROM agent_chat_conversations WHERE chat_id = 'chat-b'")
	require.NoError(t, err)
	require.NoError(t, runner.Close())

	Boot(t, h)

	assert.Equal(t, rows, Held(t, h, "chat-b"))
	assert.Equal(t, Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody).Rows, Held(t, h, "chat-a"))
}

func TestBoot_TurnsInLegacyFilesWrittenAfreshAreImportedAfterTheChat(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatA())
	Boot(t, h)
	rows := Held(t, h, "chat-a")
	for _, db := range []string{filepath.Join(h.Store(), chatdb.ActivityDB), filepath.Join(viewhome.StoreDir(t, h), chatdb.RunnerDB)} {
		require.NoError(t, os.Remove(db))
	}
	require.NoError(t, os.RemoveAll(filepath.Join(h.Root(), "chats")))
	ledgercorpus.WriteLegacy(t, h, later())

	Boot(t, h)

	got := Held(t, h, "chat-a")
	require.Greater(t, len(got), len(rows))
	assert.Equal(t, rows, got[:len(rows)], "the chat's rows are kept as they were")
	added := Convert(t, later(), ledgercorpus.Nobody).Rows
	require.Len(t, got[len(rows):], len(added))
	for i, r := range got[len(rows):] {
		assert.Equal(t, added[i].Kind, r.Kind)
		assert.Equal(t, added[i].Body, r.Body)
	}
	before := testutil.TreeSnapshot(t, h)
	Boot(t, h)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

const StepNumber = catalog.ChatLedger

func Boot(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	require.NoError(t, BootLogging(t, h, slog.Default()))
}

func BootLogging(
	t *testing.T,
	h home.Home,
	log *slog.Logger,
) error {
	t.Helper()
	cat, err := migrate.NewCatalog(step.Step{Number: StepNumber, Name: "chat-ledger", Phase: step.PreOpen, Plan: chatledger.Plan, Recurs: true})
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, apply.Options{Version: "v-test", Log: log})
	require.NoError(t, err)
	err = sess.RunPreOpen(context.Background(), apply.Routines{StepNumber: chatledger.Impl()})
	require.NoError(t, sess.Close())
	return err
}

func Held(
	t *testing.T,
	h home.Home,
	chatID string,
) (
	rows []row.Row,
) {
	t.Helper()
	require.NoError(t, run.WithStore(t.Context(), h, func(s *ledgerstore.Store) (err error) {
		rows, err = s.Read(context.Background(), chatID, 0, 0)
		return err
	}))
	return rows
}

func AppendTo(
	t *testing.T,
	h home.Home,
	chatID string,
	rows ...row.Row,
) {
	t.Helper()
	require.NoError(t, run.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		_, _, err := s.Append(context.Background(), chatID, rows...)
		return err
	}))
}

func Convert(
	t *testing.T,
	in chat.Chat,
	owner chatimport.Owner,
) chatimport.Result {
	t.Helper()
	res, err := convert.Chat(in, owner)
	require.NoError(t, err)
	return res
}
