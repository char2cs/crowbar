package theme

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/row"
)

const hostThemeID = "host"

type Themes struct {
	rows row.Rows[Row]
}

func NewThemes(
	rows row.Rows[Row],
) *Themes {
	return &Themes{rows: rows}
}

func (s *Themes) Get(
	ctx context.Context,
) (
	theme Row,
	ok bool,
	err error,
) {
	row, err := s.rows.FindByKey(ctx, hostThemeID)
	if err != nil {
		return Row{}, false, fmt.Errorf("terminal: get theme: %w", err)
	}
	if row == nil {
		return Row{}, false, nil
	}
	return *row, true, nil
}

func (s *Themes) Set(
	ctx context.Context,
	theme Row,
) error {
	theme.ID = hostThemeID
	if err := s.rows.Save(ctx, theme); err != nil {
		return fmt.Errorf("terminal: set theme: %w", err)
	}
	return nil
}
