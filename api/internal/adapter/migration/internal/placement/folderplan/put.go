package folderplan

import (
	"context"
	"errors"
	"io"

	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
)

const folderPutSuffix = "#folder"

func PutFolderItem(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	scope string,
	item Item,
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
	item Item,
) error {
	key := scope + folderPutSuffix
	if cp.Done(key) {
		return nil
	}
	write := intake.Write{Folder: item.Folder, Allocation: item.Allocation, Image: item.Icon}
	if err := session.PutFolder(ctx, write); err != nil {
		return err
	}
	return cp.Mark(key, tally.Counts{})
}

func mintFolderThread(
	ctx context.Context,
	session Session,
	item Item,
) error {
	if item.Mint == "" {
		return nil
	}
	return session.MintThread(ctx, intake.Minted{
		ID:     item.Mint,
		Space:  item.Folder.Space,
		Folder: item.Folder.ID,
		Cwd:    item.Folder.Path,
	})
}

func CloseSession(
	session io.Closer,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
