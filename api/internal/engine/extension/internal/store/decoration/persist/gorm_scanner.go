package persist

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

const scannedColumns = "owner, space, target_kind, target_id, surface, items, revision"

type gormScanner struct {
	db *gorm.DB
}

func (s gormScanner) Scan(
	ctx context.Context,
	scope subject.Scope,
) (
	found []stored.Entry,
	err error,
) {
	query := s.db.WithContext(ctx).Model(&persisted.EntryRecord{}).Select(scannedColumns)
	for column, value := range scopeFilters(scope) {
		query = query.Where(column+" = ?", value)
	}
	rows, err := query.Rows()
	if err != nil {
		return nil, fmt.Errorf("decoration: scan: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var record persisted.EntryRecord
	targets := []any{
		&record.Owner,
		&record.Space,
		&record.TargetKind,
		&record.TargetID,
		&record.Surface,
		&record.Items,
		&record.Revision,
	}
	for rows.Next() {
		if err = rows.Scan(targets...); err != nil {
			return nil, fmt.Errorf("decoration: scan: %w", err)
		}
		found = append(found, record.Entry())
	}
	return found, rows.Err()
}

func scopeFilters(
	scope subject.Scope,
) (
	filters map[string]string,
) {
	candidates := map[string]string{
		"owner":       scope.Owner.String(),
		"space":       scope.Space,
		"target_kind": string(scope.Target.Kind),
		"target_id":   scope.Target.ID,
	}
	filters = map[string]string{}
	for column, value := range candidates {
		if value != "" {
			filters[column] = value
		}
	}
	return filters
}
