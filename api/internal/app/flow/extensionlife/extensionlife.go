package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/cancellation"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/installation"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/power"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler"
)

func New(
	deps Deps,
) Flows {
	cancel := cancellation.New(deps.Files, deps.Settler)
	install := installation.New(
		deps.Packages, cancel, deps.Spaces, deps.Folders, deps.Settings, deps.Storage, deps.Secrets, deps.Chats,
	)
	switcher := power.New(cancel, deps.Power, deps.Chats)
	return Flows{
		Install: install,
		Switch:  switcher,
		Cancel:  cancel,
		Drain:   queue.New(deps.Files, deps.Settler, install, deps.Records, deps.Failures, deps.Changes),
		Sync:    reconciler.New(deps.Sweep, deps.Events, deps.Listing, switcher, install),
	}
}
