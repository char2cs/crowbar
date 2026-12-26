package reconcile

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
)

type Flows struct {
	Follow   tracking.Reconcile
	Boot     bootstrap.Boot
	Resume   retrial.Retry
	Removals stored.Removals
}
