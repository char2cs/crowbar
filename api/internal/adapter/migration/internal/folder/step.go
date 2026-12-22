package folder

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const folderPutSuffix = "#folder"

type folderStep struct {
	source      snapshot.Source
	chats       ownership.Chats
	destination Destination
}

func Impl(
	source snapshot.Source,
	chats ownership.Chats,
	destination Destination,
) (
	impl migrateapply.Routine,
) {
	return migrateapply.Routine{Apply: folderStep{source: source, chats: chats, destination: destination}.apply}
}

func (s folderStep) apply(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
	err error,
) {
	present, err := location.Present(env.Home)
	if err != nil || !present {
		return nil, err
	}
	snapshot, err := s.source.Snapshot(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: folders: read legacy store: %w", err)
	}
	chats, err := s.chats.Chats(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: folders: read legacy chats: %w", err)
	}
	items, err := folderplan.Folders(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: folders: open destination: %w", err)
	}
	defer CloseFolderSession(session, &err)
	return nil, writeFolderItems(ctx, session, cp, items)
}

func writeFolderItems(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	items []folderplan.Item,
) error {
	for _, item := range items {
		if err := writeFolderItem(ctx, session, cp, item); err != nil {
			return err
		}
	}
	return nil
}

func writeFolderItem(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	item folderplan.Item,
) error {
	if cp.Done(item.Key) {
		return nil
	}
	if err := PutFolderItem(ctx, session, cp, item.Key, item); err != nil {
		return fmt.Errorf("migration: folders: write %s: %w", item.Key, err)
	}
	if err := cp.Mark(item.Key, item.Counts); err != nil {
		return fmt.Errorf("migration: folders: checkpoint %s: %w", item.Key, err)
	}
	return nil
}

func PutFolderItem(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	scope string,
	item folderplan.Item,
) error {
	if item.Folder.ID == "" {
		return nil
	}
	if err := putFolderOnce(ctx, session, cp, scope, item); err != nil {
		return err
	}
	return mintFolderThread(ctx, session, item)
}

func putFolderOnce(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	scope string,
	item folderplan.Item,
) error {
	key := scope + folderPutSuffix
	if cp.Done(key) {
		return nil
	}
	write := Write{Folder: item.Folder, Allocation: item.Allocation, Image: item.Icon}
	if err := session.PutFolder(ctx, write); err != nil {
		return err
	}
	return cp.Mark(key, tally.Counts{})
}

func mintFolderThread(
	ctx context.Context,
	session Session,
	item folderplan.Item,
) error {
	if item.Mint == "" {
		return nil
	}
	return session.MintThread(ctx, Thread{
		ID:     item.Mint,
		Space:  item.Folder.Space,
		Folder: item.Folder.ID,
		Cwd:    item.Folder.Path,
	})
}

func CloseFolderSession(
	session io.Closer,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
