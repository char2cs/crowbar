package store

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Settings struct {
	rows adapterstore.ScopedStore[row, string]
}

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	settings Settings,
	err error,
) {
	rows, err := gormstore.NewFromDB[row, string](db)
	if err != nil {
		return Settings{}, fmt.Errorf("repository/setting: store: %w", err)
	}
	if _, err := outbox.New(ctx, db); err != nil {
		return Settings{}, fmt.Errorf("repository/setting: outbox: %w", err)
	}
	return Settings{rows: rows}, nil
}

func (s Settings) ByKey(
	ctx context.Context,
	key domainsetting.Key,
	space string,
) (
	value *domainsetting.Value,
	err error,
) {
	found, err := s.rows.FindByKey(ctx, rowID(key, space))
	if err != nil {
		return nil, fmt.Errorf("repository/setting: find by key: %w", err)
	}
	if found == nil {
		return nil, nil
	}
	mapped := found.toValue()
	return &mapped, nil
}

func (s Settings) ByPrefix(
	ctx context.Context,
	prefix string,
) (
	values []domainsetting.Value,
	err error,
) {
	matches, err := s.rows.FindWhere(ctx, row{Prefix: prefix})
	if err != nil {
		return nil, fmt.Errorf("repository/setting: find by prefix: %w", err)
	}
	values = make([]domainsetting.Value, 0, len(matches))
	for _, r := range matches {
		values = append(values, r.toValue())
	}
	slices.SortFunc(values, compareValues)
	return values, nil
}

func compareValues(
	a domainsetting.Value,
	b domainsetting.Value,
) int {
	return strings.Compare(rowID(a.Key, a.Space), rowID(b.Key, b.Space))
}
