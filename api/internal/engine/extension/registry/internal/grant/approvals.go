package grant

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

type Approvals struct {
	Registering interface {
		Register(
			ctx context.Context,
			owner extension.ID,
			ask Ask,
		) error

		RegisterBundled(
			ctx context.Context,
			owner extension.ID,
			ask Ask,
			decision Decision,
		) error

		Remove(
			ctx context.Context,
			owner extension.ID,
		) error
	}
	Deciding interface {
		Approve(
			ctx context.Context,
			id string,
			decision Decision,
		) error

		Revoke(
			ctx context.Context,
			id string,
			decision Decision,
		) error

		Owner(
			id string,
		) (
			owner extension.ID,
			err error,
		)
	}
	Checking interface {
		Check(
			ctx context.Context,
			owner extension.ID,
			capability Capability,
		) error

		List(
			ctx context.Context,
			owner extension.ID,
		) (
			grants []Grant,
			err error,
		)

		Hosts(
			ctx context.Context,
			owner extension.ID,
		) (
			hosts []string,
			err error,
		)
	}
	Updating interface {
		Update(
			ctx context.Context,
			owner extension.ID,
			next Ask,
		) (
			outcome Verdict,
			err error,
		)

		Accept(
			ctx context.Context,
			owner extension.ID,
			next Ask,
			decision Decision,
		) error

		TurnOn(
			ctx context.Context,
			turn Turn,
		) error
	}
}

func New(
	books Books,
	atomic store.Atomic[Book, extension.ID],
) Approvals {
	held := newApprovals(books, atomic)
	return Approvals{Registering: held, Deciding: held, Checking: held, Updating: held}
}

func Process(
	name string,
) Capability {
	return ask.Process(name)
}

func Net(
	host string,
) Capability {
	return ask.Net(host)
}

func Use(
	iface string,
) Capability {
	return ask.Use(iface)
}

func ParseID(
	id string,
) (
	extension domainextension.ID,
	granted Capability,
	err error,
) {
	return entry.ParseID(id)
}

func Diff(
	previous Ask,
	next Ask,
) Change {
	return ask.Diff(previous, next)
}
