package migration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"time"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func Impl() migrate.Impl {
	return migrate.Impl{Apply: apply}
}

const noteBytes = 2048

var errNotAsConverted = errors.New("chatledger: the ledger is not what the conversion wrote")

var errSessionIndex = errors.New("chatledger: the session index cannot be read")

var errUnconvertible = errors.New("chatledger: chat cannot be converted")

func apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
	err error,
) {
	stamp, err := legacyStamp(env.Home)
	if err != nil || stamp == "" {
		return nil, err
	}
	src, err := openSource(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	ids, err := src.ids(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := census(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		err = withStore(ctx, env.Home, func(store *ledgerstore.Store) (err error) {
			stored, checkpointed := chatledgerStore{store, store}, chatledgerCheckpoints{cp, cp}
			total, err = convertAll(ctx, env.Log, stored, checkpointed, chatledgerLegacyHome{ids: ids, load: src.load, counts: counts})
			return err
		})
	}
	if err != nil {
		return total, err
	}
	owed := migrate.Counts{retryingChats: total[retryingChats]}
	note, noted := cp.Noted(stampKey)
	current := noted && note.Detail == stamp
	if !current || note.Counts[retryingChats] != owed[retryingChats] {
		err = cp.Note(stampKey, migrate.Note{Detail: stamp, Counts: owed})
	}
	return total, err
}

func importChat(
	ctx context.Context,
	log *slog.Logger,
	store chatledgerStore,
	chat ChatledgerLegacyChat,
) (
	ChatledgerResult,
	error,
) {
	res, err := convertOver(ctx, log, store, chat)
	if err != nil {
		return ChatledgerResult{}, err
	}
	if len(res.Skipped) > 0 {
		log.WarnContext(ctx, "chatledger: skipped records", "chat_id", chat.ChatID, "skipped", clip(strings.Join(res.Skipped, "; "), noteBytes))
	}
	if err := unlessCommittedBefore(ctx, store, chat.ChatID, res.Rows, importSafely(ctx, log, store, chat.ChatID, res.Rows)); err != nil {
		return res, err
	}
	return res, landedAsWritten(ctx, store, chat, int64(len(res.Rows)))
}

func convertOver(
	ctx context.Context,
	log *slog.Logger,
	store chatledgerStore,
	chat ChatledgerLegacyChat,
) (
	ChatledgerResult,
	error,
) {
	var ownerErr error
	res, err := convertSafely(ctx, log, chat, func(
		provider string,
		sessionID string,
	) (
		string,
		bool,
	) {
		chatID, ok, err := store.SessionOwner(ctx, provider, sessionID)
		ownerErr = errors.Join(ownerErr, err)
		return chatID, ok
	})
	if ownerErr != nil {
		return ChatledgerResult{}, fmt.Errorf("%w: chat %s: %w", errSessionIndex, chat.ChatID, ownerErr)
	}
	if err != nil {
		return ChatledgerResult{}, fmt.Errorf("%w: %w", errUnconvertible, err)
	}
	return res, nil
}

func unlessCommittedBefore(
	ctx context.Context,
	store chatledgerStore,
	chatID string,
	rows []ledger.Row,
	err error,
) error {
	if !errors.Is(err, ledgerstore.ErrChatNotEmpty) {
		return err
	}
	held, readErr := store.Read(ctx, chatID, 0, 0)
	if readErr != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chatID, readErr)
	}
	if reflect.DeepEqual(held, rows) {
		return nil
	}
	return err
}

func landedAsWritten(
	ctx context.Context,
	store chatledgerStore,
	chat ChatledgerLegacyChat,
	rows int64,
) error {
	held, err := store.Read(ctx, chat.ChatID, 0, 0)
	if err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chat.ChatID, err)
	}
	st := ledger.Fold(chat.ChatID, held)
	if st.Head() != rows {
		return fmt.Errorf("%w: chat %s: it holds %d rows, the import wrote %d", errNotAsConverted, chat.ChatID, st.Head(), rows)
	}
	if err := AtRest(st, adoptedBy(chat)); err != nil {
		return fmt.Errorf("%w: chat %s: %w", errNotAsConverted, chat.ChatID, err)
	}
	return nil
}

func importSafely(
	ctx context.Context,
	log *slog.Logger,
	store chatledgerStore,
	chatID string,
	rows []ledger.Row,
) (err error) {
	defer func() {
		if p := recover(); p != nil {
			log.ErrorContext(ctx, "chatledger: the import of a chat panicked", "chat_id", chatID, "panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("%w: import %s: panic: %v", errUnconvertible, chatID, p)
		}
	}()
	return store.Import(ctx, chatID, rows)
}

func convertSafely(
	ctx context.Context,
	log *slog.Logger,
	chat ChatledgerLegacyChat,
	owner ChatledgerOwner,
) (
	res ChatledgerResult,
	err error,
) {
	defer func() {
		if p := recover(); p != nil {
			log.ErrorContext(ctx, "chatledger: the conversion of a chat panicked", "chat_id", chat.ChatID, "panic", p, "stack", string(debug.Stack()))
			res, err = ChatledgerResult{}, fmt.Errorf("chatledger: convert %s: panic: %v", chat.ChatID, p)
		}
	}()
	return ConvertChat(chat, owner)
}

func withStore(
	ctx context.Context,
	h home.Home,
	fn func(*ledgerstore.Store) error,
) error {
	if err := os.MkdirAll(h.Store(), storeDirMode); err != nil {
		return fmt.Errorf("chatledger: open the ledger: %w", err)
	}
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), ledgerstore.FileName))
	if err != nil {
		return fmt.Errorf("chatledger: open the ledger: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("chatledger: open the ledger: %w", err)
	}
	store, err := ledgerstore.Open(ctx, db, time.Now)
	if err == nil {
		err = fn(store)
	}
	return errors.Join(err, sqlDB.Close())
}

func adoptedBy(chat ChatledgerLegacyChat) (out ChatledgerRunnerSet) {
	out = ChatledgerRunnerSet{}
	for _, r := range chat.Runners {
		out[r.ID] = true
	}
	return out
}

func oldest(chat ChatledgerLegacyChat) time.Time {
	var ts []time.Time
	for _, c := range chat.Conversations {
		ts = append(ts, c.FirstSeenAt)
	}
	for _, t := range chat.Turns {
		ts = append(ts, t.StartedAt)
	}
	for _, p := range chat.Prompts {
		ts = append(ts, p.CreatedAt)
	}
	return earliest(ts...)
}
