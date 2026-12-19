package store

import (
	"context"
	"database/sql"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	aggregatepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const (
	readonceKey  = "folder:"
	offsetQuery  = "SELECT COALESCE(MAX(seq), 0) FROM " + outbox.Table
	rowsOrdering = "folder, position"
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
		func() error { return tx.Where("space = ?", space).Order("thread").Find(&aggregate.Threads).Error },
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
