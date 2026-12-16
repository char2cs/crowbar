package extension

import (
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Ports struct {
	Registry   *registry.Registry
	Wasm       Wasm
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
