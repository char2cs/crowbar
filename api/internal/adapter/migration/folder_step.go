package migration

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const folderPutSuffix = "#folder"

type folderStep struct {
	source      SpaceSource
	chats       FolderChats
	destination FolderDestination
}

func FoldersImpl(
	source SpaceSource,
	chats FolderChats,
	destination FolderDestination,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: folderStep{source: source, chats: chats, destination: destination}.apply}
}

func (s folderStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
	err error,
) {
	present, err := legacyStorePresent(env.Home)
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
	items, err := planFolders(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: folders: open destination: %w", err)
	}
	defer closeFolderSession(session, &err)
	return nil, writeFolderItems(ctx, session, cp, items)
}

func writeFolderItems(
	ctx context.Context,
	session FolderSession,
	cp *migrate.Checkpoints,
	items []folderItem,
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
	session FolderSession,
	cp *migrate.Checkpoints,
	item folderItem,
) error {
	if cp.Done(item.key) {
		return nil
	}
	if err := putFolderItem(ctx, session, cp, item.key, item); err != nil {
		return fmt.Errorf("migration: folders: write %s: %w", item.key, err)
	}
	if err := cp.Mark(item.key, item.counts); err != nil {
		return fmt.Errorf("migration: folders: checkpoint %s: %w", item.key, err)
	}
	return nil
}

func putFolderItem(
	ctx context.Context,
	session FolderSession,
	cp *migrate.Checkpoints,
	scope string,
	item folderItem,
) error {
	if item.folder.ID == "" {
		return nil
	}
	if err := putFolderOnce(ctx, session, cp, scope, item); err != nil {
		return err
	}
	return mintFolderThread(ctx, session, item)
}

func putFolderOnce(
	ctx context.Context,
	session FolderSession,
	cp *migrate.Checkpoints,
	scope string,
	item folderItem,
) error {
	key := scope + folderPutSuffix
	if cp.Done(key) {
		return nil
	}
	write := FolderWrite{Folder: item.folder, Allocation: item.allocation, Image: item.icon}
	if err := session.PutFolder(ctx, write); err != nil {
		return err
	}
	return cp.Mark(key, migrate.Counts{})
}

func mintFolderThread(
	ctx context.Context,
	session FolderSession,
	item folderItem,
) error {
	if item.mint == "" {
		return nil
	}
	return session.MintThread(ctx, FolderThread{
		ID:     item.mint,
		Space:  item.folder.Space,
		Folder: item.folder.ID,
		Cwd:    item.folder.Path,
	})
}

func closeFolderSession(
	session io.Closer,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
