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

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/port"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/read"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func Impl() migrateapply.Routine {
	return migrateapply.Routine{Apply: apply}
}

var ErrNotAsConverted = errors.New("chatledger: the ledger is not what the conversion wrote")

var errSessionIndex = errors.New("chatledger: the session index cannot be read")

var ErrUnconvertible = errors.New("chatledger: chat cannot be converted")

func apply(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total migratetally.Counts,
	err error,
) {
	stamp, err := plan.LegacyStamp(env.Home)
	if err != nil || stamp == "" {
		return nil, err
	}
	src, err := read.OpenSource(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	ids, err := src.Ids(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := plan.Census(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		err = WithStore(ctx, env.Home, func(store *ledgerstore.Store) (err error) {
			stored, checkpointed := port.Store{History: store, Writer: store}, port.Checkpoints{Marks: cp, Notebook: cp}
			total, err = ConvertAll(ctx, env.Log, stored, checkpointed, legacychat.Home{Ids: ids, Load: src.Load, Counts: counts})
			return err
		})
	}
	if err != nil {
		return total, err
	}
	owed := migratetally.Counts{plan.RetryingChats: total[plan.RetryingChats]}
	note, noted := cp.Noted(plan.StampKey)
	current := noted && note.Detail == stamp
	if !current || note.Counts[plan.RetryingChats] != owed[plan.RetryingChats] {
		err = cp.Note(plan.StampKey, migratetally.Note{Detail: stamp, Counts: owed})
	}
	return total, err
}

func importChat(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
	chat legacychat.Chat,
) (
	output.Result,
	error,
) {
	res, err := convertOver(ctx, log, store, chat)
	if err != nil {
		return output.Result{}, err
	}
	if len(res.Skipped) > 0 {
		log.WarnContext(ctx, "chatledger: skipped records", "chat_id", chat.ChatID, "skipped", output.Clip(strings.Join(res.Skipped, "; "), output.NoteBytes))
	}
	if err := unlessCommittedBefore(ctx, store, chat.ChatID, res.Rows, importSafely(ctx, log, store, chat.ChatID, res.Rows)); err != nil {
		return res, err
	}
	return res, LandedAsWritten(ctx, store, chat, int64(len(res.Rows)))
}

func convertOver(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
	chat legacychat.Chat,
) (
	output.Result,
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
		return output.Result{}, fmt.Errorf("%w: chat %s: %w", errSessionIndex, chat.ChatID, ownerErr)
	}
	if err != nil {
		return output.Result{}, fmt.Errorf("%w: %w", ErrUnconvertible, err)
	}
	return res, nil
}

func unlessCommittedBefore(
	ctx context.Context,
	store port.Store,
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
	store port.Store,
	chat legacychat.Chat,
	rows int64,
) error {
	held, err := store.Read(ctx, chat.ChatID, 0, 0)
	if err != nil {
		return fmt.Errorf("chatledger: chat %s: %w", chat.ChatID, err)
	}
	st := ledger.Fold(chat.ChatID, held)
	if st.Head() != rows {
		return fmt.Errorf("%w: chat %s: it holds %d rows, the import wrote %d", ErrNotAsConverted, chat.ChatID, st.Head(), rows)
	}
	if err := convert.AtRest(st, adoptedBy(chat)); err != nil {
		return fmt.Errorf("%w: chat %s: %w", ErrNotAsConverted, chat.ChatID, err)
	}
	return nil
}

func importSafely(
	ctx context.Context,
	log *slog.Logger,
	store port.Store,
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
	log *slog.Logger,
	chat legacychat.Chat,
	owner output.Owner,
) (
	res output.Result,
	err error,
) {
	defer func() {
		if p := recover(); p != nil {
			log.ErrorContext(ctx, "chatledger: the conversion of a chat panicked", "chat_id", chat.ChatID, "panic", p, "stack", string(debug.Stack()))
			res, err = output.Result{}, fmt.Errorf("chatledger: convert %s: panic: %v", chat.ChatID, p)
		}
	}()
	return convert.Chat(chat, owner)
}

func WithStore(
	ctx context.Context,
	h home.Home,
	fn func(*ledgerstore.Store) error,
) error {
	if err := os.MkdirAll(h.Store(), place.StoreDirMode); err != nil {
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

func adoptedBy(chat legacychat.Chat) (out output.RunnerSet) {
	out = output.RunnerSet{}
	for _, r := range chat.Runners {
		out[r.ID] = true
	}
	return out
}
