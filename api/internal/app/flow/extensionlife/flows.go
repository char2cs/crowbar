package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/cancellation"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/installation"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/power"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler"
)

type Flows struct {
	Install installation.Installer
	Switch  power.Switcher
	Cancel  cancellation.Canceller
	Drain   queue.Drainer
	Sync    reconciler.Syncer
}
