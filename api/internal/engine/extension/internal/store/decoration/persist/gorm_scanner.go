package persist

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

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
	var records []persisted.EntryRecord
	query := s.db.WithContext(ctx)
	for column, value := range scopeFilters(scope) {
		query = query.Where(column+" = ?", value)
	}
	if err = query.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("decoration: scan: %w", err)
	}
	for _, record := range records {
		found = append(found, record.Entry())
	}
	return found, nil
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
