package run

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run/ledgerwrite"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func ConvertAll(
	ctx context.Context,
	deps Deps,
	log *slog.Logger,
	store ledgerwrite.Store,
	cp ledgerwrite.Checkpoints,
	legacy chat.Home,
) (
	migratetally.Counts,
	error,
) {
	unmarked := migratetally.Counts{}
	owed := chatimport.Recorded{Marked: cp.Marked, Noted: cp.Noted}
	var failed []failedImport
	imported := 0
	for _, chatID := range legacy.Ids {
		if err := ctx.Err(); err != nil {
			return nonZero(unmarked), err
		}
		n := legacy.Counts[chatID]
		convert, err := owes(ctx, deps, log, store, cp, legacy, owed.Owed(chatID, n), chatID, n)
		if err != nil {
			return nonZero(unmarked), err
		}
		if !convert {
			continue
		}
		legacyChat, err := legacy.Load(ctx, chatID)
		if err != nil {
			return nonZero(unmarked), err
		}
		landed, err := attempt(ctx, deps, log, store, cp, legacyChat, n)
		switch {
		case defers(ctx, err):
			failed = append(failed, failedImport{chatID: legacyChat.ChatID, n: n, err: err})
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
		unmarked.Add(migratetally.Counts{chatimport.RetryingChats: waiting})
	}
	return nonZero(unmarked), err
}

func attempt(
	ctx context.Context,
	deps Deps,
	log *slog.Logger,
	store ledgerwrite.Store,
	cp ledgerwrite.Checkpoints,
	legacyChat chat.Chat,
	n int64,
) (
	bool,
	error,
) {
	res, err := importChat(ctx, deps, log, store, legacyChat)
	if err != nil && stopsOrRetries(ctx, err) {
		return false, err
	}
	if err != nil {
		return false, giveUp(ctx, log, store, cp, legacyChat.ChatID, n, err)
	}
	counts := migratetally.Counts{"rows": int64(len(res.Rows)), "skipped_rows": int64(len(res.Skipped)), chatimport.LegacyRecords: n}
	if err := cp.Mark(legacyChat.ChatID, counts); err != nil {
		return false, fmt.Errorf("chatledger: chat %s: %w", legacyChat.ChatID, err)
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
	deps Deps,
	log *slog.Logger,
	store ledgerwrite.Store,
	cp ledgerwrite.Checkpoints,
	legacy chat.Home,
	duty chatimport.Duty,
	chatID string,
	n int64,
) (
	bool,
	error,
) {
	switch duty {
	case chatimport.DutyConvert:
		return true, nil
	case chatimport.DutyCatchUp:
		return false, catchUp(ctx, deps, log, store, cp, legacy, chatID, n)
	case chatimport.DutyNone:
	}
	return false, nil
}

func giveUp(
	ctx context.Context,
	log *slog.Logger,
	store ledgerwrite.Store,
	cp ledgerwrite.Checkpoints,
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
	store ledgerwrite.Store,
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
	cp ledgerwrite.Checkpoints,
	failed []failedImport,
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
		if note, _ := cp.Noted(chatimport.SkippedKey(f.chatID)); note.Counts["converter"] == 0 {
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
	cp ledgerwrite.Checkpoints,
	chatID string,
	n int64,
	why error,
) error {
	msg, counts := "chatledger: skipped a chat that cannot be converted", migratetally.Counts{chatimport.LegacyRecords: n, "converter": chatimport.ConverterVersion}
	level := slog.LevelWarn
	switch {
	case errors.Is(why, ledgerstore.ErrChatNotEmpty):
		msg = "chatledger: skipped a chat whose ledger already holds rows; its legacy history is not imported, and the chat says so"
	case errors.Is(why, ErrNotAsConverted):
		msg = "chatledger: skipped a chat whose import did not land as converted; its rows are kept, it is not tried again"
	case retried(why) != nil:
		counts["attempts"] = attempts(cp, chatID) + 1
		msg = "chatledger: skipped a chat whose import failed; the next boot tries it again"
		if counts["attempts"] < chatimport.ImportAttempts {
			counts["converter"] = 0
			break
		}
		msg, level = fmt.Sprintf("chatledger: skipped a chat whose import failed at %d boots; it is not tried again until a newer converter", chatimport.ImportAttempts), slog.LevelError
	}
	detail := chatimport.Clip(why.Error(), chatimport.NoteBytes)
	log.Log(ctx, level, msg, "chat_id", chatID, "err", detail, "attempts", counts["attempts"])
	if err := cp.Note(chatimport.SkippedKey(chatID), migratetally.Note{Detail: detail, Counts: counts}); err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chatID, err)
	}
	return nil
}

func attempts(
	cp ledgerwrite.Checkpoints,
	chatID string,
) int64 {
	note, ok := cp.Noted(chatimport.SkippedKey(chatID))
	if !ok || note.Counts["converter"] != 0 {
		return 0
	}
	return note.Counts["attempts"]
}

func recordChange(
	ctx context.Context,
	log *slog.Logger,
	cp ledgerwrite.Checkpoints,
	chatID string,
	n int64,
) error {
	counts, _ := cp.Marked(chatID)
	log.WarnContext(ctx, "chatledger: an older build added to a converted chat; the additions are not in the ledger",
		"chat_id", chatID, "legacy_records", n, "converted_records", counts[chatimport.LegacyRecords])
	note := migratetally.Note{
		Detail: "legacy records added after the conversion are not in the ledger",
		Counts: migratetally.Counts{chatimport.LegacyRecords: n, "converted_records": counts[chatimport.LegacyRecords]},
	}
	if err := cp.Note(chatimport.ChangedKey(chatID), note); err != nil {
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
