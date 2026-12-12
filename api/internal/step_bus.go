package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

func openBus(
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.bus = buildBus(in.adapters, in.repos, e.clock)
	events := in.bus
	return in, func(context.Context) error { return events.Close() }, nil
}

func buildBus(
	adapters *adapter.Container,
	repos *app.Repositories,
	clock Clock,
) *bus.Bus {
	log := adapters.Log()
	return bus.New(log, log, log, repos.SpaceOpener, outboxSources(adapters), outbox.Append, clock)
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
