package courier

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (s *postal) valid(
	ctx context.Context,
	item collection.Planned,
	footer wittypes.Footer,
) bool {
	if !wellFormed(footer) {
		slog.WarnContext(ctx, "slot: dropped malformed footer", "extension", item.Extension)
		return false
	}
	declared, err := s.extensions.DeclaresSubmit(ctx, item.Extension, footer.Submit)
	if err != nil || !declared {
		slog.WarnContext(ctx, "slot: dropped footer with undeclared submit",
			"extension", item.Extension, "submit", footer.Submit, "err", err)
		return false
	}
	return true
}

func wellFormed(
	footer wittypes.Footer,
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
