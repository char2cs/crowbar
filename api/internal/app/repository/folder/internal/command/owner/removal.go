package owner

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type Removal struct {
	Origin           origin.Origin
	InsidePrepare    bool
	PathExists       bool
	LeaseHeldByOther bool
}
