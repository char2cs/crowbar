package owner

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Removal struct {
	Origin           event.Origin
	InsidePrepare    bool
	PathExists       bool
	LeaseHeldByOther bool
}
