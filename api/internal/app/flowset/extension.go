package flowset

import (
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit/footer"
)

type Extension struct {
	Life     extensionlife.Flows
	delivery delivery.Follower
	relay    delivery.Follower
	presence delivery.Follower
	Slot     slot.Courier
}

func newExtension(
	in dependency.Inputs,
) (
	flows Extension,
) {
	repos := in.Repositories
	host := in.Engines.Extensions
	bench := in.Engines.Workbench
	events := in.Engines.Bus
	slots := footer.NewSlotCaller(host.Space, host.Dispatch)
	incoming := host.Display.Local()
	packages := struct {
		extension.Package
		extension.Decision
	}{host.Package, host.Decision}
	flows.Life = extensionlife.New(extensionlife.Deps{
		Packages: packages,
		Power:    host.Power,
		Chats:    in.Engines.Agents.Background,
		Spaces:   repos.Space.Reader,
		Folders:  repos.Folder,
		Settings: repos.SettingValues,
		Storage:  in.Storage,
		Secrets:  in.Broker.Purger,
		Files:    incoming,
		Settler:  incoming,
		Records:  in.Registry.Records,
		Failures: in.Registry.Accepting,
		Changes:  bench.File,
		Sweep:    in.Broker.Sweeper,
		Events:   events,
		Listing:  registry.NewRecordList(in.Registry),
	})
	flows.delivery = delivery.New(events, bench.File, repos.Space.Reader, repos.Folder, in.Registry.Subscriptions)
	relayed := struct {
		extension.Dispatch
		extension.Space
		extension.Grant
	}{host.Dispatch, host.Space, host.Grant}
	flows.relay = delivery.NewRelay(
		events,
		in.Registry.Subscriptions,
		relayed,
		repos.Space.Reader,
		repos.Folder,
		in.Engines.Agents.ExtensionThreads,
		in.Files.Exists,
	)
	flows.presence = delivery.NewPresence(events, host.Space)
	flows.Slot = slot.New(repos.Folder, in.Registry.Footing, slots, events, host.Target, in.Clock)
	return flows
}
