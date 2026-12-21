package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

const keyMatch = "owner = ? AND space = ? AND target_kind = ? AND target_id = ? AND surface = ?"

type gormEntries struct {
	db *gorm.DB
}

func (e gormEntries) Find(
	ctx context.Context,
	key subject.Key,
) (
	found *stored.Entry,
	err error,
) {
	var records []persisted.EntryRecord
	err = e.db.WithContext(ctx).
		Where(keyMatch, keyArgs(key)...).
		Limit(1).
		Find(&records).Error
	if err != nil {
		return nil, fmt.Errorf("decoration: find %s: %w", key, err)
	}
	if len(records) == 0 {
		return nil, nil
	}
	entry := records[0].Entry()
	return &entry, nil
}

func (e gormEntries) Put(
	ctx context.Context,
	entry stored.Entry,
) error {
	record := persisted.RecordOf(entry)
	err := e.db.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&record).Error
	if err != nil {
		return fmt.Errorf("decoration: put %s: %w", entry.Key, err)
	}
	return nil
}

func (e gormEntries) Delete(
	ctx context.Context,
	key subject.Key,
) error {
	err := e.db.WithContext(ctx).Where(keyMatch, keyArgs(key)...).Delete(&persisted.EntryRecord{}).Error
	if err != nil {
		return fmt.Errorf("decoration: delete %s: %w", key, err)
	}
	return nil
}

func keyArgs(
	key subject.Key,
) (
	args []any,
) {
	return []any{key.Owner.String(), key.Space, string(key.Target.Kind), key.Target.ID, key.Surface}
}
