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
	source Source
}

func NewHost(
	source Source,
) *Host {
	return &Host{source: source}
}

func (h *Host) Get(
	ctx context.Context,
) (
	theme Theme,
	err error,
) {
	row, _, err := h.source.Get(ctx)
	if err != nil {
		return Theme{}, fmt.Errorf("terminal: host theme: %w", err)
	}
	return Theme{Background: row.Background, Foreground: row.Foreground}, nil
}

func (h *Host) Set(
	ctx context.Context,
	theme Theme,
) error {
	parsedBackground := ParseHex(theme.Background) != nil
	parsedForeground := ParseHex(theme.Foreground) != nil
	if !parsedBackground && !parsedForeground {
		return ErrUnparseable
	}
	current, _, err := h.source.Get(ctx)
	if err != nil {
		return fmt.Errorf("terminal: set host theme: %w", err)
	}
	if parsedBackground {
		current.Background = theme.Background
	}
	if parsedForeground {
		current.Foreground = theme.Foreground
	}
	return h.source.Set(ctx, current)
}
