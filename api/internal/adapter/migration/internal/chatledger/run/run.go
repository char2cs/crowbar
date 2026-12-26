package run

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

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run/ledgerwrite"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Impl(
	deps Deps,
) migrateapply.Routine {
	return migrateapply.Routine{Apply: func(
		ctx context.Context,
		env step.Env,
		cp *savepoint.Checkpoints,
	) (
		migratetally.Counts,
		error,
	) {
		return apply(ctx, deps, env, cp)
	}}
}

var ErrNotAsConverted = errors.New("chatledger: the ledger is not what the conversion wrote")

var errSessionIndex = errors.New("chatledger: the session index cannot be read")

var ErrUnconvertible = errors.New("chatledger: chat cannot be converted")

func apply(
	ctx context.Context,
	deps Deps,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total migratetally.Counts,
	err error,
) {
	stamp, err := chatdb.LegacyStamp(env.Home, chatimport.ConverterVersion)
	if err != nil || stamp == "" {
		return nil, err
	}
	src, err := deps.OpenSource(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	ids, err := src.Ids(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := chatdb.Census(ctx, storesqlite.OpenReadOnly, env.Home)
	if err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		err = WithStore(ctx, env.Home, func(store *ledgerstore.Store) (err error) {
			stored, checkpointed := ledgerwrite.Store{History: store, Writer: store}, ledgerwrite.Checkpoints{Marks: cp, Notebook: cp}
			total, err = ConvertAll(ctx, deps, env.Log, stored, checkpointed, chat.Home{Ids: ids, Load: src.Load, Counts: counts})
			return err
		})
	}
	if err != nil {
		return total, err
	}
	owed := migratetally.Counts{chatimport.RetryingChats: total[chatimport.RetryingChats]}
	note, noted := cp.Noted(chatimport.StampKey)
	current := noted && note.Detail == stamp
	if !current || note.Counts[chatimport.RetryingChats] != owed[chatimport.RetryingChats] {
		err = cp.Note(chatimport.StampKey, migratetally.Note{Detail: stamp, Counts: owed})
	}
	return total, err
}

func importChat(
	ctx context.Context,
	deps Deps,
	log *slog.Logger,
	store ledgerwrite.Store,
	legacyChat chat.Chat,
) (
	chatimport.Result,
	error,
) {
	res, err := convertOver(ctx, deps, log, store, legacyChat)
	if err != nil {
		return chatimport.Result{}, err
	}
	if len(res.Skipped) > 0 {
		log.WarnContext(ctx, "chatledger: skipped records", "chat_id", legacyChat.ChatID, "skipped", chatimport.Clip(strings.Join(res.Skipped, "; "), chatimport.NoteBytes))
	}
	if err := unlessCommittedBefore(ctx, store, legacyChat.ChatID, res.Rows, importSafely(ctx, log, store, legacyChat.ChatID, res.Rows)); err != nil {
		return res, err
	}
	return res, LandedAsWritten(ctx, deps, store, legacyChat, int64(len(res.Rows)))
}

func convertOver(
	ctx context.Context,
	deps Deps,
	log *slog.Logger,
	store ledgerwrite.Store,
	legacyChat chat.Chat,
) (
	chatimport.Result,
	error,
) {
	var ownerErr error
	res, err := convertSafely(ctx, deps, log, legacyChat, func(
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
		return chatimport.Result{}, fmt.Errorf("%w: chat %s: %w", errSessionIndex, legacyChat.ChatID, ownerErr)
	}
	if err != nil {
		return chatimport.Result{}, fmt.Errorf("%w: %w", ErrUnconvertible, err)
	}
	return res, nil
}

func unlessCommittedBefore(
	ctx context.Context,
	store ledgerwrite.Store,
	chatID string,
	rows []ledgerrow.Row,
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

func LandedAsWritten(
	ctx context.Context,
	deps Deps,
	store ledgerwrite.Store,
	legacyChat chat.Chat,
	rows int64,
) error {
	held, err := store.Read(ctx, legacyChat.ChatID, 0, 0)
	if err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", legacyChat.ChatID, err)
	}
	st := ledger.Fold(legacyChat.ChatID, held)
	if st.Head() != rows {
		return fmt.Errorf("%w: chat %s: it holds %d rows, the import wrote %d", ErrNotAsConverted, legacyChat.ChatID, st.Head(), rows)
	}
	if err := deps.AtRest(st, deps.Adopted(legacyChat)); err != nil {
		return fmt.Errorf("%w: chat %s: %w", ErrNotAsConverted, legacyChat.ChatID, err)
	}
	return nil
}

func importSafely(
	ctx context.Context,
	log *slog.Logger,
	store ledgerwrite.Store,
	chatID string,
	rows []ledgerrow.Row,
) (err error) {
	defer func() {
		if p := recover(); p != nil {
			log.ErrorContext(ctx, "chatledger: the import of a chat panicked", "chat_id", chatID, "panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("%w: import %s: panic: %v", ErrUnconvertible, chatID, p)
		}
	}()
	return store.Import(ctx, chatID, rows)
}

func convertSafely(
	ctx context.Context,
	deps Deps,
	log *slog.Logger,
	legacyChat chat.Chat,
	owner chatimport.Owner,
) (
	res chatimport.Result,
	err error,
) {
	defer func() {
		if p := recover(); p != nil {
			log.ErrorContext(ctx, "chatledger: the conversion of a chat panicked", "chat_id", legacyChat.ChatID, "panic", p, "stack", string(debug.Stack()))
			res, err = chatimport.Result{}, fmt.Errorf("chatledger: convert %s: panic: %v", legacyChat.ChatID, p)
		}
	}()
	return deps.Chat(legacyChat, owner)
}

func WithStore(
	ctx context.Context,
	h home.Home,
	fn func(*ledgerstore.Store) error,
) error {
	if err := os.MkdirAll(h.Store(), location.StoreDirMode); err != nil {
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
