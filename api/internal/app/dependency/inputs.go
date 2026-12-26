package dependency

import (
	"github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Inputs struct {
	Repositories *Repositories
	Engines      *engine.Container
	Registry     registry.Registry
	Broker       broker.Broker
	Storage      extension.Storage
	Toolset      toolset.Lister
	Clock        Clock
	Identifiers  Identifiers
	Files        Files
	Home         string
	StateRoot    string
}
