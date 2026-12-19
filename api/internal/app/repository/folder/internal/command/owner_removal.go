package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type OwnerRemoval struct {
	Origin           origin.Origin
	InsidePrepare    bool
	PathExists       bool
	LeaseHeldByOther bool
}
