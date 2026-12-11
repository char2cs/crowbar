package slot

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func (s *Slot) valid(
	ctx context.Context,
	item planned,
	footer runtime.Footer,
) bool {
	if !wellFormed(footer) {
		slog.WarnContext(ctx, "slot: dropped malformed footer", "extension", item.extension)
		return false
	}
	declared, err := s.extensions.DeclaresSubmit(ctx, item.extension, footer.Submit)
	if err != nil || !declared {
		slog.WarnContext(ctx, "slot: dropped footer with undeclared submit",
			"extension", item.extension, "submit", footer.Submit, "err", err)
		return false
	}
	return true
}

func wellFormed(
	footer runtime.Footer,
) bool {
	if footer.Submit == "" {
		return false
	}
	seen := make(map[string]struct{}, len(footer.Fields))
	for _, field := range footer.Fields {
		_, repeated := seen[field.Id]
		unnamed := field.Id == "" || field.Label == ""
		if unnamed || repeated {
			return false
		}
		seen[field.Id] = struct{}{}
	}
	return true
}
