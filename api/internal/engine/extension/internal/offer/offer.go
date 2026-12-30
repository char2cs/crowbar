package offer

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func New(
	catalog release.Catalog,
	installed registry.Registry,
	logger *slog.Logger,
) (
	reader Reader,
	reviewer Reviewer,
) {
	stored := &storedReader{catalog: catalog, installed: installed}
	return stored, &reviews{reader: stored, installed: installed, logger: logger}
}
