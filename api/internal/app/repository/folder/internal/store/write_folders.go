package store

import (
	"context"
	"database/sql"
)

const (
	upsertFolder = `INSERT OR REPLACE INTO folders
		(id, space, parent, ord, owner, owner_key, path, icon, title_from, font, label, subtext, view,
		 state_kind, state_operation, state_reason, detached, rev, for_thread)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	deleteFolder  = "DELETE FROM folders WHERE id = ?"
	deleteIgnore  = "DELETE FROM ignore_patterns WHERE folder = ?"
	insertIgnore  = "INSERT INTO ignore_patterns (folder, position, space, pattern) VALUES (?, ?, ?, ?)"
	deleteIconRef = "DELETE FROM icon_refs WHERE folder = ?"
	insertIconRef = "INSERT INTO icon_refs (folder, space, ref) VALUES (?, ?, ?)"
)

func writeFolders(
	ctx context.Context,
	conn *sql.Tx,
	after Aggregate,
	changes []folderChange,
) error {
	for _, change := range changes {
		if err := writeFolder(ctx, conn, after, change); err != nil {
			return err
		}
	}
	return nil
}

func writeFolder(
	ctx context.Context,
	conn *sql.Tx,
	after Aggregate,
	change folderChange,
) error {
	record := change.Record
	if err := clearFolder(ctx, conn, record.ID); err != nil {
		return err
	}
	if change.gone() {
		return nil
	}
	err := exec(ctx, conn, upsertFolder,
		record.ID, record.Space, record.Parent, record.Order, record.Owner, record.OwnerKey,
		record.Path, record.Icon, record.TitleFrom, record.Font, record.Label, record.Subtext,
		record.View, record.StateKind, record.StateOperation, record.StateReason,
		record.Detached, record.Rev, record.ForThread)
	if err != nil {
		return err
	}
	if err := writeIgnore(ctx, conn, record, after.Ignore[record.ID]); err != nil {
		return err
	}
	return writeIconRef(ctx, conn, record)
}

func clearFolder(
	ctx context.Context,
	conn *sql.Tx,
	id string,
) error {
	for _, query := range []string{deleteFolder, deleteIgnore, deleteIconRef} {
		if err := exec(ctx, conn, query, id); err != nil {
			return err
		}
	}
	return nil
}

func writeIgnore(
	ctx context.Context,
	conn *sql.Tx,
	record FolderRecord,
	patterns []string,
) error {
	for position, pattern := range patterns {
		if err := exec(ctx, conn, insertIgnore, record.ID, position, record.Space, pattern); err != nil {
			return err
		}
	}
	return nil
}

func writeIconRef(
	ctx context.Context,
	conn *sql.Tx,
	record FolderRecord,
) error {
	ref, isImage := ImageDigest(record.Icon)
	if !isImage {
		return nil
	}
	return exec(ctx, conn, insertIconRef, record.ID, record.Space, ref)
}
