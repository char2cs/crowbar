package registry

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/exit"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
)

type Registry struct {
	Installing interface {
		Install(
			ctx context.Context,
			offered Candidate,
		) error

		Declare(
			offer Offer,
		) error

		Redeclare(
			offer Offer,
		) error
	}
	Powering interface {
		Enable(
			ctx context.Context,
			id extension.ID,
		) error

		Disable(
			ctx context.Context,
			id extension.ID,
		) error
	}
	Removing interface {
		BeginRemoval(
			ctx context.Context,
			id extension.ID,
		) error

		Remove(
			ctx context.Context,
			id extension.ID,
		) error
	}
	Staging interface {
		Decide(
			ctx context.Context,
			offered Candidate,
		) (
			Outcome,
			error,
		)

		Stage(
			ctx context.Context,
			offered Candidate,
		) error

		Unstage(
			ctx context.Context,
			id extension.ID,
		) error
	}
	Accepting interface {
		Accept(
			ctx context.Context,
			id extension.ID,
			storageVersion int,
		) error

		Fail(
			ctx context.Context,
			id extension.ID,
			reason string,
		) error

		IdentifyAll(
			ctx context.Context,
		) error
	}
	Records interface {
		Find(
			ctx context.Context,
			id extension.ID,
		) (
			*Record,
			error,
		)

		List(
			ctx context.Context,
		) (
			[]*Record,
			error,
		)

		Entry(
			id extension.ID,
		) (
			entry Entry,
			declared bool,
		)
	}
	Cataloguing interface {
		Contributions() Snapshot

		Tools(
			id extension.ID,
		) []ToolDefinition

		Hermes(
			order []string,
		) ToolSelection
	}
	Reading interface {
		Display(
			id extension.ID,
		) (
			name string,
			active bool,
		)

		On(
			id extension.ID,
		) bool

		Installed() []extension.ID
	}
	Contributing interface {
		Settings(
			id extension.ID,
		) []Setting

		Template(
			id extension.ID,
			name string,
		) (
			command launch.Command,
			declared bool,
		)

		Hosts(
			ctx context.Context,
			id extension.ID,
		) (
			[]string,
			error,
		)
	}
	Routing interface {
		Route(
			requested string,
		) (
			Provision,
			error,
		)

		Uses(
			id extension.ID,
		) []string

		Catalogue() Catalogue
	}
	Declared interface {
		OwnsPanel(
			id extension.ID,
			panel string,
		) bool

		EventSchema(
			id extension.ID,
			name string,
		) (
			schema json.RawMessage,
			declared bool,
		)

		FolderOwners() []FolderOwner
	}
	Actions interface {
		RenameAction(
			owner extension.ID,
		) (
			action string,
			declared bool,
		)

		RetryAction(
			owner extension.ID,
		) (
			action string,
			declared bool,
		)

		HeldAction(
			owner extension.ID,
			action string,
		) bool
	}
	Footing interface {
		DeclaresFooter(
			ctx context.Context,
			owner extension.ID,
		) (
			declared bool,
			err error,
		)

		Footers(
			ctx context.Context,
		) (
			footers []extension.ID,
			err error,
		)

		DeclaresSubmit(
			ctx context.Context,
			owner extension.ID,
			submit string,
		) (
			declared bool,
			err error,
		)
	}
	Subscriptions interface {
		Subscribing() (
			subscribing []extension.ID,
		)

		Subscribes(
			ctx context.Context,
			id extension.ID,
			name event.Name,
		) (
			subscribed bool,
			err error,
		)

		WatchIgnore(
			owner string,
		) (
			globs []string,
			subscribed bool,
		)
	}
	Approvals interface {
		Grants() Grants
	}

	held *holdings
}

func New(
	records store.Backend[Record, extension.ID],
	grants store.Backend[Book, extension.ID],
	emitter signal.Emitter,
) Registry {
	held := newHoldings(records, grants, emitter)
	return Registry{
		Installing: held, Powering: held, Removing: held, Staging: held, Accepting: held, Records: held,
		Cataloguing: held, Reading: held, Contributing: held, Routing: held, Declared: held,
		Actions: held, Footing: held, Subscriptions: held, Approvals: held, held: held,
	}
}

func ProcessCapability(
	name string,
) Capability {
	return grant.Process(name)
}

func NetCapability(
	host string,
) Capability {
	return grant.Net(host)
}

func UseCapability(
	iface string,
) Capability {
	return grant.Use(iface)
}

func NewReader(
	packages Package,
) *Reader {
	return contribution.NewReader(packages)
}

func Decode(
	data []byte,
) (
	unpack.Spec,
	error,
) {
	return contribution.Decode(data)
}

func ExitOf(
	message string,
) int {
	return exit.Of(message)
}

func NewBootOwners(
	registry Registry,
) interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		extension.BootOpStanding,
		error,
	)
} {
	return standing.NewBootOwners(registry.held.standing)
}

func NewCallDirectory(
	registry Registry,
) interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		extension.ExtcallStanding,
		error,
	)
} {
	return standing.NewCallDirectory(registry.held.standing)
}

func NewRecordList(
	registry Registry,
) interface {
	List(
		ctx context.Context,
	) (
		records []record.Entry,
		err error,
	)
} {
	return standing.NewRecordList(registry.held)
}

func NewToolServers(
	registry Registry,
) interface {
	Extensions(
		ctx context.Context,
	) (
		servers []domaintool.Server,
		err error,
	)
} {
	return standing.NewToolServers(registry.Reading, registry.held.declarations.Looking, registry.held.grants.Checking, registry.held.tools)
}
