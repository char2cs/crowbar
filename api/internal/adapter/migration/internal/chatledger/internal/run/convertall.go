package run

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/port"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func ConvertAll(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
	cp port.Checkpoints,
	legacy legacychat.Home,
) (
	migratetally.Counts,
	error,
) {
	unmarked := migratetally.Counts{}
	owed := plan.Recorded{Marked: cp.Marked, Noted: cp.Noted}
	var failed []chatledgerFailedImport
	imported := 0
	for _, chatID := range legacy.Ids {
		if err := ctx.Err(); err != nil {
			return nonZero(unmarked), err
		}
		n := legacy.Counts[chatID]
		convert, err := owes(ctx, log, store, cp, legacy, owed.Owed(chatID, n), chatID, n)
		if err != nil {
			return nonZero(unmarked), err
		}
		if !convert {
			continue
		}
		chat, err := legacy.Load(ctx, chatID)
		if err != nil {
			return nonZero(unmarked), err
		}
		landed, err := attempt(ctx, log, store, cp, chat, n)
		switch {
		case defers(ctx, err):
			failed = append(failed, chatledgerFailedImport{chatID: chat.ChatID, n: n, err: err})
		case err != nil:
			return nonZero(unmarked), err
		case landed:
			imported++
		default:
			unmarked.Add(migratetally.Counts{"skipped_chats": 1})
		}
	}
	waiting, err := charge(ctx, log, cp, failed, imported)
	if err == nil && len(failed) > 0 {
		unmarked.Add(migratetally.Counts{"skipped_chats": int64(len(failed))})
	}
	if waiting > 0 {
		unmarked.Add(migratetally.Counts{plan.RetryingChats: waiting})
	}
	return nonZero(unmarked), err
}

func attempt(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
	cp port.Checkpoints,
	chat legacychat.Chat,
	n int64,
) (
	bool,
	error,
) {
	res, err := importChat(ctx, log, store, chat)
	if err != nil && stopsOrRetries(ctx, err) {
		return false, err
	}
	if err != nil {
		return false, giveUp(ctx, log, store, cp, chat.ChatID, n, err)
	}
	counts := migratetally.Counts{"rows": int64(len(res.Rows)), "skipped_rows": int64(len(res.Skipped)), plan.LegacyRecords: n}
	if err := cp.Mark(chat.ChatID, counts); err != nil {
		return false, fmt.Errorf("chatledger: chat %s: %w", chat.ChatID, err)
	}
	return true, nil
}

func defers(
	ctx context.Context,
	err error,
) bool {
	return err != nil && !stops(ctx, err) && retried(err) != nil
}

func stopsOrRetries(
	ctx context.Context,
	err error,
) bool {
	return stops(ctx, err) || retried(err) != nil
}

func stops(
	ctx context.Context,
	err error,
) bool {
	return errors.Is(err, errSessionIndex) || interrupted(ctx, err) || storeWide(err)
}

func owes(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
	cp port.Checkpoints,
	legacy legacychat.Home,
	duty plan.Duty,
	chatID string,
	n int64,
) (
	bool,
	error,
) {
	switch duty {
	case plan.DutyConvert:
		return true, nil
	case plan.DutyCatchUp:
		return false, catchUp(ctx, log, store, cp, legacy, chatID, n)
	case plan.DutyNone:
	}
	return false, nil
}

func giveUp(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
	cp port.Checkpoints,
	chatID string,
	n int64,
	why error,
) error {
	if errors.Is(why, ledgerstore.ErrChatNotEmpty) {
		if err := sayNotImported(ctx, store, chatID); err != nil {
			return err
		}
	}
	return skip(ctx, log, cp, chatID, n, why)
}

func sayNotImported(
	ctx context.Context,
	store port.Store,
	chatID string,
) error {
	held, err := store.Read(ctx, chatID, 0, 0)
	if err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chatID, err)
	}
	if slices.ContainsFunc(held, saysNotImported) {
		return nil
	}
	r, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.Unreadable, Detail: HistoryNotImported})
	if err == nil {
		_, _, err = store.Append(ctx, chatID, r)
	}
	if err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chatID, err)
	}
	return nil
}

func saysNotImported(r ledgerrow.Row) bool {
	if r.Kind != ledgerrow.KindMarker {
		return false
	}
	b, err := ledgerrow.DecodeBody[ledgermarker.Marker](r)
	return err == nil && b.Detail == HistoryNotImported
}

const HistoryNotImported = "This chat's history from before the upgrade could not be imported; the old daemon's files still hold it"

func charge(
	ctx context.Context,
	log *slog.Logger,
	cp port.Checkpoints,
	failed []chatledgerFailedImport,
	imported int,
) (
	owed int64,
	err error,
) {
	if len(failed) > 1 && imported == 0 {
		return 0, failed[0].err
	}
	for _, f := range failed {
		if err := skip(ctx, log, cp, f.chatID, f.n, f.err); err != nil {
			return 0, err
		}
		if note, _ := cp.Noted(plan.SkippedKey(f.chatID)); note.Counts["converter"] == 0 {
			owed++
		}
	}
	return owed, nil
}

const (
	sqliteBusy     = 5
	sqliteLocked   = 6
	sqliteNoMem    = 7
	sqliteReadOnly = 8
	sqliteIOErr    = 10
	sqliteCorrupt  = 11
	sqliteFull     = 13
	sqliteCantOpen = 14
)

func storeWide(err error) bool {
	var coded interface{ Code() int }
	if !errors.As(err, &coded) {
		return false
	}
	switch coded.Code() & 0xff {
	case sqliteBusy, sqliteLocked, sqliteNoMem, sqliteReadOnly, sqliteIOErr, sqliteCorrupt, sqliteFull, sqliteCantOpen:
		return true
	}
	return false
}

func retried(err error) error {
	settled := []error{ledgerstore.ErrChatNotEmpty, ErrUnconvertible, ErrNotAsConverted}
	if slices.ContainsFunc(settled, func(target error) bool { return errors.Is(err, target) }) {
		return nil
	}
	return err
}

func interrupted(
	ctx context.Context,
	err error,
) bool {
	return ctx.Err() != nil && errors.Is(err, ctx.Err())
}

func skip(
	ctx context.Context,
	log *slog.Logger,
	cp port.Checkpoints,
	chatID string,
	n int64,
	why error,
) error {
	msg, counts := "chatledger: skipped a chat that cannot be converted", migratetally.Counts{plan.LegacyRecords: n, "converter": plan.ConverterVersion}
	level := slog.LevelWarn
	switch {
	case errors.Is(why, ledgerstore.ErrChatNotEmpty):
		msg = "chatledger: skipped a chat whose ledger already holds rows; its legacy history is not imported, and the chat says so"
	case errors.Is(why, ErrNotAsConverted):
		msg = "chatledger: skipped a chat whose import did not land as converted; its rows are kept, it is not tried again"
	case retried(why) != nil:
		counts["attempts"] = attempts(cp, chatID) + 1
		msg = "chatledger: skipped a chat whose import failed; the next boot tries it again"
		if counts["attempts"] < plan.ImportAttempts {
			counts["converter"] = 0
			break
		}
		msg, level = fmt.Sprintf("chatledger: skipped a chat whose import failed at %d boots; it is not tried again until a newer converter", plan.ImportAttempts), slog.LevelError
	}
	detail := output.Clip(why.Error(), output.NoteBytes)
	log.Log(ctx, level, msg, "chat_id", chatID, "err", detail, "attempts", counts["attempts"])
	if err := cp.Note(plan.SkippedKey(chatID), migratetally.Note{Detail: detail, Counts: counts}); err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chatID, err)
	}
	return nil
}

func attempts(
	cp port.Checkpoints,
	chatID string,
) int64 {
	note, ok := cp.Noted(plan.SkippedKey(chatID))
	if !ok || note.Counts["converter"] != 0 {
		return 0
	}
	return note.Counts["attempts"]
}

func recordChange(
	ctx context.Context,
	log *slog.Logger,
	cp port.Checkpoints,
	chatID string,
	n int64,
) error {
	counts, _ := cp.Marked(chatID)
	log.WarnContext(ctx, "chatledger: an older build added to a converted chat; the additions are not in the ledger",
		"chat_id", chatID, "legacy_records", n, "converted_records", counts[plan.LegacyRecords])
	note := migratetally.Note{
		Detail: "legacy records added after the conversion are not in the ledger",
		Counts: migratetally.Counts{plan.LegacyRecords: n, "converted_records": counts[plan.LegacyRecords]},
	}
	if err := cp.Note(plan.ChangedKey(chatID), note); err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chatID, err)
	}
	return nil
}

func nonZero(c migratetally.Counts) migratetally.Counts {
	if len(c) == 0 {
		return nil
	}
	return c
}
