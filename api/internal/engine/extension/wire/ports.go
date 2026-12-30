package wire

import (
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Ports struct {
	Registry registry.Registry
	Wasm     interface {
		instance.Runtime
		CacheEntries() (
			count int,
			err error,
		)
	}
	Broker      broker.Broker
	Clock       clock.Source
	Logger      *slog.Logger
	Home        string
	UserHome    string
	CrowbarHome string
	Bundled     bundle.Bundle
	State       *os.Root
	Folders     FolderPorts
	Threads     port.ThreadPorts
	Operations  port.OperationPorts
	ToolLimits  port.ToolLimits
	Storage     StoragePorts
	Stores      Stores
	Spaces      space.Reader
	Settings    space.SettingReader
	Retirer     space.SettingRetirer
	Identifiers port.Identifiers
	Emitter     signal.Emitter
	Signals     signal.Sender
}
