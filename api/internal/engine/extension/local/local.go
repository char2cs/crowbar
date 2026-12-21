package local

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/inbox"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/queue"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Local struct {
	Queueing queue.Requests
	Inbox    inbox.Inbox
	History  History
}

func New(
	home string,
	database string,
	logger *slog.Logger,
) Local {
	specs := declaration.Decoder(registry.Decode)
	opened := &directory{
		unpacker: bundle.NewUnpacker(home, specs, nil),
		incoming: incoming.New(home, logger),
		bundles:  serve.New(home, specs),
		database: database,
		logger:   logger,
	}
	return Local{Queueing: opened, Inbox: opened, History: opened}
}
