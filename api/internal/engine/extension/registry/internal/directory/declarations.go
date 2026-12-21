package directory

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type Declarations struct {
	Registering interface {
		Add(
			offer contribution.Offer,
		) error

		Hold(
			offer contribution.Offer,
		)

		Forget(
			id domainextension.ID,
		)
	}
	Activating interface {
		Serve(
			offer contribution.Offer,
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
			id extension.ID,
			name string,
		) (
			command launch.Command,
			declared bool,
		)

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
	}
	Reading interface {
		Entry(
			id extension.ID,
		) (
			entry contribution.Entry,
			declared bool,
		)

		Settings(
			id extension.ID,
		) []contribution.Setting

		Uses(
			id extension.ID,
		) []string
	}
	Showing interface {
		Display(
			id extension.ID,
		) (
			name string,
			enabled bool,
		)

		On(
			id extension.ID,
		) bool
	}
}

func New() Declarations {
	held := newBook()
	return Declarations{Registering: held, Activating: held, Looking: held, Routing: held, Viewing: held, Reading: held, Showing: held}
}
