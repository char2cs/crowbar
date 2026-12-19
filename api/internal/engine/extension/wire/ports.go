package wire

import (
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Ports struct {
	Registry *registry.Registry
	Wasm     interface {
		runtime.Runtime
		CacheEntries() (
			count int,
			err error,
		)
	}
	Broker     *broker.Broker
	Logger     *slog.Logger
	Home       string
	Bundled    []byte
	State      *os.Root
	Folders    FolderPorts
	Threads    ThreadPorts
	Operations OperationPorts
	Storage    StoragePorts
	Stores     Stores
	Spaces     port.SpaceReader
	Settings   port.SettingReader
	Emitter    port.Emitter
	Signals    port.Signaler
}
