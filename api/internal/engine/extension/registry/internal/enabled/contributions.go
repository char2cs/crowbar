package enabled

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type Contributions struct {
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
			_ context.Context,
			extension domainextension.ID,
		) (
			declared bool,
			err error,
		)

		Footers(
			_ context.Context,
		) (
			footers []domainextension.ID,
			err error,
		)

		DeclaresSubmit(
			_ context.Context,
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
			_ context.Context,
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
}

func New(
	catalog *contribution.Catalog,
) Contributions {
	held := newBook(catalog)
	return Contributions{Actions: held, Footing: held, Subscriptions: held}
}
