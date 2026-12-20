package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/opener"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
	"github.com/char2cs/crowbar/api/internal/option"
)

func openBus(
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	opener, err := opener.New(in.adapters.Store(adapter.Space))
	if err != nil {
		return layers{}, nil, err
	}
	in.bus = buildBus(in.adapters, opener, e.clock)
	bindBusIdle(e.cfg.BindIdle, in.bus)
	events := in.bus
	return in, func(context.Context) error { return events.Close() }, nil
}

func buildBus(
	adapters *adapter.Container,
	opener opener.Opener,
	clock option.Clock,
) *bus.Bus {
	log := adapters.Log()
	return bus.New(log, log, opener, outboxSources(adapters), outbox.Append, clock)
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
