package local

import (
	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/inbox"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/queue"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Local interface {
	queue.Requests
	inbox.Inbox
	History
}

func New(
	home string,
	database string,
	reserved domainbundle.Bundle,
) Local {
	specs := declaration.Decoder(registry.Decode)
	return &directory{
		unpacker: bundle.NewUnpacker(home, specs, nil, reserved),
		carried:  reserved,
		incoming: incoming.New(home),
		bundles:  serve.New(home, specs),
		database: database,
	}
}
