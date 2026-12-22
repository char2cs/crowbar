package enabled

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Contributions struct {
	Actions interface {
		RenameAction(
			owner domainextension.ID,
		) (
			action string,
			declared bool,
		)

		RetryAction(
			owner domainextension.ID,
		) (
			action string,
			declared bool,
		)

		HeldAction(
			owner domainextension.ID,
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
			owner domainextension.ID,
			submit string,
		) (
			declared bool,
			err error,
		)
	}
	Subscriptions interface {
		Subscribing() (
			subscribing []domainextension.ID,
		)

		Subscribes(
			_ context.Context,
			id domainextension.ID,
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
