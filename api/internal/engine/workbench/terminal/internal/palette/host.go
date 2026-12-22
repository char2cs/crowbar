package palette

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnparseable = problem.New(
	problem.InvalidArgument,
	`theme requires at least one parseable colour ("#rgb", "#rrggbb" or "#rrggbbaa")`,
)

type Host struct {
	themes ThemeStore
}

func NewHost(
	themes ThemeStore,
) *Host {
	return &Host{themes: themes}
}

func (h *Host) Theme(
	ctx context.Context,
) (
	theme Theme,
	err error,
) {
	row, _, err := h.themes.Get(ctx)
	if err != nil {
		return Theme{}, fmt.Errorf("terminal: host theme: %w", err)
	}
	return Theme{Background: row.Background, Foreground: row.Foreground}, nil
}

func (h *Host) SetTheme(
	ctx context.Context,
	theme Theme,
) error {
	parsedBackground := ParseHex(theme.Background) != nil
	parsedForeground := ParseHex(theme.Foreground) != nil
	if !parsedBackground && !parsedForeground {
		return ErrUnparseable
	}
	current, _, err := h.themes.Get(ctx)
	if err != nil {
		return fmt.Errorf("terminal: set host theme: %w", err)
	}
	if parsedBackground {
		current.Background = theme.Background
	}
	if parsedForeground {
		current.Foreground = theme.Foreground
	}
	return h.themes.Set(ctx, current)
}
