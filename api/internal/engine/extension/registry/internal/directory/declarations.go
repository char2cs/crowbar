package directory

import (
	"encoding/json"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type Declarations struct {
	Registering interface {
		Add(
			offer contribution.Offer,
			standing record.Position,
		) error

		Hold(
			offer contribution.Offer,
			standing record.Position,
		)

		Forget(
			id domainextension.ID,
		)
	}
	Activating interface {
		Serve(
			offer contribution.Offer,
			standing record.Position,
		)

		Activate(
			id domainextension.ID,
		)

		Deactivate(
			id domainextension.ID,
		)
	}
	Looking interface {
		Lookup(
			id domainextension.ID,
		) (
			held Declaration,
			ok bool,
		)

		Installed() []domainextension.ID

		Compare(
			a domainextension.ID,
			b domainextension.ID,
		) int

		RequireFree(
			offer contribution.Offer,
		) error
	}
	Routing interface {
		Route(
			requested string,
		) (
			Provision,
			error,
		)

		Provisions() (
			all []Provision,
		)

		FolderOwners() (
			owners []FolderOwner,
		)
	}
	Viewing interface {
		Template(
			id domainextension.ID,
			name string,
		) (
			command launch.Command,
			declared bool,
		)

		OwnsPanel(
			id domainextension.ID,
			panel string,
		) bool

		Draws(
			id domainextension.ID,
			surface string,
		) bool

		Names(
			id domainextension.ID,
			name string,
		) bool

		Constrains(
			id domainextension.ID,
			op string,
		) bool

		Takes(
			id domainextension.ID,
			event string,
		) bool

		EventSchema(
			id domainextension.ID,
			name string,
		) (
			schema json.RawMessage,
			declared bool,
		)
	}
	Reading interface {
		Entry(
			id domainextension.ID,
		) (
			entry contribution.Entry,
			declared bool,
		)

		Settings(
			id domainextension.ID,
		) []contribution.Setting

		Uses(
			id domainextension.ID,
		) []string
	}
	Showing interface {
		Display(
			id domainextension.ID,
		) (
			name string,
			enabled bool,
		)

		On(
			id domainextension.ID,
		) bool
	}
}
