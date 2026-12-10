package decoration

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type gormScanner struct {
	db *gorm.DB
}

func (s gormScanner) Scan(
	ctx context.Context,
	scope Scope,
) (
	found []Entry,
	err error,
) {
	var records []EntryRecord
	query := s.db.WithContext(ctx)
	for column, value := range scopeFilters(scope) {
		query = query.Where(column+" = ?", value)
	}
	if err = query.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("decoration: scan: %w", err)
	}
	for _, record := range records {
		found = append(found, record.entry())
	}
	return found, nil
}

func scopeFilters(
	scope Scope,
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
