package terminal

import (
	"context"
	"fmt"
)

const hostThemeID = "host"

type StoreThemes struct {
	rows StoreRows[StoreTheme]
}

func NewStoreThemes(
	rows StoreRows[StoreTheme],
) *StoreThemes {
	return &StoreThemes{rows: rows}
}

func (s *StoreThemes) Get(
	ctx context.Context,
) (
	theme StoreTheme,
	ok bool,
	err error,
) {
	row, err := s.rows.FindByKey(ctx, hostThemeID)
	if err != nil {
		return StoreTheme{}, false, fmt.Errorf("terminal: get theme: %w", err)
	}
	if row == nil {
		return StoreTheme{}, false, nil
	}
	return *row, true, nil
}

func (s *StoreThemes) Set(
	ctx context.Context,
	theme StoreTheme,
) error {
	theme.ID = hostThemeID
	if err := s.rows.Save(ctx, theme); err != nil {
		return fmt.Errorf("terminal: set theme: %w", err)
	}
	return nil
}
