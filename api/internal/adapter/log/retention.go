package log

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/adapter/log/internal/table"
)

const (
	retentionAge   = 7 * 24 * time.Hour
	retentionCount = 10000
)

type retention struct {
	db *gorm.DB
}

func floorOf(
	ctx context.Context,
	db *gorm.DB,
	source string,
) (
	seq int64,
	err error,
) {
	var rows []table.Floor
	err = db.WithContext(ctx).
		Where("source = ?", source).
		Find(&rows).Error
	if err != nil {
		return 0, fmt.Errorf("log: floor: %s: %w", source, err)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].Seq, nil
}

func (l *retention) Retain(
	ctx context.Context,
	now time.Time,
) error {
	err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return retainAll(tx, now)
	})
	if err != nil {
		return fmt.Errorf("log: retain: %w", err)
	}
	return nil
}

func retainAll(
	tx *gorm.DB,
	now time.Time,
) error {
	var sources []string
	err := tx.Model(&table.Fact{}).
		Distinct("source").
		Pluck("source", &sources).Error
	if err != nil {
		return fmt.Errorf("sources: %w", err)
	}
	for _, source := range sources {
		if err := retainSource(tx, source, now); err != nil {
			return err
		}
	}
	return pruneCursors(tx)
}

func pruneCursors(
	tx *gorm.DB,
) error {
	err := tx.Where(
		"seq < (SELECT seq FROM log_floors WHERE log_floors.source = log_cursors.source)",
	).Delete(&table.Cursor{}).Error
	if err != nil {
		return fmt.Errorf("prune cursors: %w", err)
	}
	return nil
}

func retainSource(
	tx *gorm.DB,
	source string,
	now time.Time,
) error {
	aged, err := agedSeq(tx, source, now.Add(-retentionAge))
	if err != nil {
		return err
	}
	excess, err := excessSeq(tx, source)
	if err != nil {
		return err
	}
	cut := max(aged, excess)
	if cut == 0 {
		return nil
	}
	err = tx.Where("source = ? AND seq <= ?", source, cut).
		Delete(&table.Fact{}).Error
	if err != nil {
		return fmt.Errorf("delete %s: %w", source, err)
	}
	return raiseFloor(tx, source, cut)
}

func agedSeq(
	tx *gorm.DB,
	source string,
	cutoff time.Time,
) (
	seq int64,
	err error,
) {
	err = tx.Model(&table.Fact{}).
		Where("source = ? AND created < ?", source, cutoff.UnixNano()).
		Select("COALESCE(MAX(seq), 0)").
		Scan(&seq).Error
	if err != nil {
		return 0, fmt.Errorf("aged %s: %w", source, err)
	}
	return seq, nil
}

func excessSeq(
	tx *gorm.DB,
	source string,
) (
	seq int64,
	err error,
) {
	var seqs []int64
	err = tx.Model(&table.Fact{}).
		Where("source = ?", source).
		Order("seq DESC").
		Offset(retentionCount).
		Limit(1).
		Pluck("seq", &seqs).Error
	if err != nil {
		return 0, fmt.Errorf("excess %s: %w", source, err)
	}
	if len(seqs) == 0 {
		return 0, nil
	}
	return seqs[0], nil
}

func raiseFloor(
	tx *gorm.DB,
	source string,
	seq int64,
) error {
	row := table.Floor{Source: source, Seq: seq}
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "source"}},
		DoUpdates: clause.Assignments(map[string]any{
			"seq": gorm.Expr("MAX(log_floors.seq, ?)", seq),
		}),
	}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("floor %s: %w", source, err)
	}
	return nil
}
