package local

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/role"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Local interface {
	role.Queueing
	role.Inbox
	role.History
}

func New(
	home string,
	database string,
	logger *slog.Logger,
) Local {
	specs := declaration.Decoder(registry.Decode)
	return &directory{
		unpacker: bundle.NewUnpacker(home, specs, nil),
		incoming: incoming.New(home, logger),
		bundles:  serve.New(home, specs),
		database: database,
		logger:   logger,
	}
}
