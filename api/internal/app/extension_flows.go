package app

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit/footer"
)

type extensionFlows struct {
	life     *extensionlife.Extensionlife
	queue    *extensionlife.Queue
	reconcil *extensionlife.Reconciler
	delivery *delivery.Delivery
	relay    *delivery.DeliverRelay
	presence *delivery.DeliverPresence
	slot     *slot.Slot
	slots    slot.Caller
}

func newExtensionFlows(
	in Inputs,
) (
	flows extensionFlows,
) {
	repos := in.Repositories
	host := in.Engines.Extensions
	bench := in.Engines.Workbench
	events := in.Engines.Bus
	flows.slots = footer.NewSlotCaller(host.Space, host.Dispatch)
	incoming := host.Display.Local()
	flows.life = extensionlife.New(host.Package, extensionlife.NewCanceller(incoming.Inbox, incoming.Inbox), host.Power, repos.Space.Reader, repos.Folder, repos.SettingValues, in.Storage, in.Broker.Purger)
	flows.queue = extensionlife.NewQueue(incoming.Inbox, incoming.Inbox, flows.life, in.Registry.Records, in.Registry.Accepting, incoming.History)
	flows.reconcil = extensionlife.NewReconciler(in.Broker.Sweeper, events, registry.NewRecordList(in.Registry), host.Power, flows.life)
	flows.delivery = delivery.New(events, bench.File, repos.Space.Reader, repos.Folder, in.Registry.Subscriptions)
	flows.relay = delivery.NewDeliverRelay(events, in.Registry.Subscriptions, host.Dispatch, repos.Space.Reader, repos.Folder)
	flows.presence = delivery.NewDeliverPresence(events, host.Space)
	flows.slot = slot.New(repos.Folder, in.Registry.Footing, flows.slots, events, host.Target, in.Clock)
	return flows
}
