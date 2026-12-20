package event

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/opener"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/option"
)

func OpenBus(
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	spaceOpener, err := opener.New(in.Adapters.Store(adapter.Space))
	if err != nil {
		return stack.Layers{}, nil, err
	}
	in.Bus = buildBus(in.Adapters, spaceOpener, e.Clock)
	bindBusIdle(e.Config.BindIdle, in.Bus)
	events := in.Bus
	return in, func(context.Context) error { return events.Close() }, nil
}

func buildBus(
	adapters *adapter.Container,
	spaceOpener opener.Opener,
	clock option.Clock,
) *bus.Bus {
	log := adapters.Log()
	return bus.New(log, log, spaceOpener, outboxSources(adapters), outbox.Append, clock)
}

func outboxSources(
	adapters *adapter.Container,
) map[string]port.Source {
	return map[string]port.Source{
		"space":     adapters.Outbox(adapter.Space),
		"folder":    adapters.Outbox(adapter.Folder),
		"client":    adapters.Outbox(adapter.Client),
		"setting":   adapters.Outbox(adapter.Setting),
		"operation": adapters.Outbox(adapter.Operation),
		"agents":    adapters.Outbox(adapter.Agents),
		"terminal":  adapters.Outbox(adapter.Terminal),
		"extension": adapters.Outbox(adapter.Extension),
	}
}
