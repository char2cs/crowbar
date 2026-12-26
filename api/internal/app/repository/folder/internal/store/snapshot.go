package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	aggregatepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	readonceKey  = "folder:"
	offsetQuery  = "SELECT COALESCE(MAX(seq), 0) FROM " + outbox.Table
	rowsOrdering = "folder, position"
	placedQuery  = "SELECT thread, space, COALESCE(folder, ''), COALESCE(parent_thread, ''), COALESCE(ord, 0) " +
		"FROM " + record.PlacementsTable + " WHERE space = ? ORDER BY thread"
)

type Snapshot struct {
	Tree        tree.Tree
	Ignore      map[string][]string
	Allocations []record.AllocationRecord
	Rev         int64
	Offset      int64
}

func (s Store) Get(
	ctx context.Context,
	space string,
) (
	Snapshot,
	error,
) {
	return readonce.Do(ctx, readonceKey+space, func() (
		Snapshot,
		error,
	) {
		return s.read(ctx, space)
	})
}

func (s Store) FolderTree(
	ctx context.Context,
	space string,
) (
	folders tree.Tree,
	err error,
) {
	aggregate := aggregatepkg.NewAggregate(space)
	if err = s.db.WithContext(ctx).Where("space = ?", space).Order("id").Find(&aggregate.Folders).Error; err != nil {
		return tree.Tree{}, fmt.Errorf("folder store: folders of %s: %w", space, err)
	}
	if folders, err = aggregate.Tree(); err != nil {
		return tree.Tree{}, fmt.Errorf("folder store: folders of %s: %w", space, err)
	}
	return folders, nil
}

func (s Store) FolderByID(
	ctx context.Context,
	space string,
	id string,
) (
	stored folder.Folder,
	found bool,
	err error,
) {
	var rows []record.FolderRecord
	err = s.db.WithContext(ctx).Where("space = ? AND id = ?", space, id).Limit(1).Find(&rows).Error
	if err != nil {
		return folder.Folder{}, false, fmt.Errorf("folder store: folder %s: %w", id, err)
	}
	if len(rows) == 0 {
		return folder.Folder{}, false, nil
	}
	if stored, err = rows[0].Folder(); err != nil {
		return folder.Folder{}, false, fmt.Errorf("folder store: folder %s: %w", id, err)
	}
	return stored, true, nil
}

func (s Store) OwnedFolder(
	ctx context.Context,
	space string,
	owner folder.Owner,
	key folder.Key,
) (
	stored folder.Folder,
	found bool,
	err error,
) {
	var rows []record.FolderRecord
	err = s.db.WithContext(ctx).
		Where("space = ? AND owner = ? AND owner_key = ?", space, owner.String(), string(key)).
		Order("id").Limit(1).Find(&rows).Error
	if err != nil {
		return folder.Folder{}, false, fmt.Errorf("folder store: folder %s of %s: %w", key, owner, err)
	}
	if len(rows) == 0 {
		return folder.Folder{}, false, nil
	}
	if stored, err = rows[0].Folder(); err != nil {
		return folder.Folder{}, false, fmt.Errorf("folder store: folder %s of %s: %w", key, owner, err)
	}
	return stored, true, nil
}

func (s Store) PlacedIn(
	ctx context.Context,
	space string,
	folderID string,
) (
	threads []domainthread.ID,
	err error,
) {
	err = s.db.WithContext(ctx).Table(record.PlacementsTable).
		Where("space = ? AND folder = ?", space, folderID).Order("ord, thread").Pluck("thread", &threads).Error
	if err != nil {
		return nil, fmt.Errorf("folder store: threads in %s: %w", folderID, err)
	}
	return threads, nil
}

func (s Store) IgnorePatternsOf(
	ctx context.Context,
	folderID string,
) (
	patterns []string,
	err error,
) {
	err = s.db.WithContext(ctx).Table(record.IgnoreTable).
		Where("folder = ?", folderID).Order("position").Pluck("pattern", &patterns).Error
	if err != nil {
		return nil, fmt.Errorf("folder store: ignore patterns of %s: %w", folderID, err)
	}
	return patterns, nil
}

func (s Store) read(
	ctx context.Context,
	space string,
) (
	snapshot Snapshot,
	err error,
) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var aggregate aggregatepkg.Aggregate
		aggregate, snapshot.Rev, snapshot.Offset, err = readRows(tx, space)
		if err != nil {
			return err
		}
		snapshot.Tree, err = aggregate.Tree()
		snapshot.Ignore = aggregate.Ignore
		snapshot.Allocations = aggregate.Allocations
		return err
	}, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Snapshot{}, fmt.Errorf("folder store: get %s: %w", space, err)
	}
	return snapshot, nil
}

func readRows(
	tx *gorm.DB,
	space string,
) (
	aggregate aggregatepkg.Aggregate,
	rev int64,
	offset int64,
	err error,
) {
	aggregate = aggregatepkg.NewAggregate(space)
	var revisions []record.RevisionRow
	var ignored []record.IgnoreRow
	reads := []func() error{
		func() error { return tx.Where("space = ?", space).Order("id").Find(&aggregate.Folders).Error },
		func() (readErr error) {
			aggregate.Threads, readErr = readPlacements(tx, space)
			return readErr
		},
		func() error { return tx.Where("space = ?", space).Order("path").Find(&aggregate.Allocations).Error },
		func() error { return tx.Where("space = ?", space).Order(rowsOrdering).Find(&ignored).Error },
		func() error { return tx.Where("space = ?", space).Find(&revisions).Error },
		func() error { return tx.Raw(offsetQuery).Scan(&offset).Error },
	}
	for _, read := range reads {
		if err = read(); err != nil {
			return aggregatepkg.Aggregate{}, 0, 0, err
		}
	}
	for _, row := range ignored {
		if aggregate.Ignore == nil {
			aggregate.Ignore = map[string][]string{}
		}
		aggregate.Ignore[row.Folder] = append(aggregate.Ignore[row.Folder], row.Pattern)
	}
	for _, row := range revisions {
		rev = row.Rev
	}
	return aggregate, rev, offset, nil
}

func readPlacements(
	tx *gorm.DB,
	space string,
) (
	placements []record.PlacementRecord,
	err error,
) {
	rows, err := tx.Raw(placedQuery, space).Rows()
	if err != nil {
		return nil, fmt.Errorf("placements: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var row record.PlacementRecord
	for rows.Next() {
		if err = rows.Scan(&row.Thread, &row.Space, &row.Folder, &row.ParentThread, &row.Order); err != nil {
			return nil, fmt.Errorf("placements: %w", err)
		}
		placements = append(placements, row)
	}
	return placements, rows.Err()
}
