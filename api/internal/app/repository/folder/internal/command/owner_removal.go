package command

import "github.com/char2cs/crowbar/api/internal/domain"

type OwnerRemoval struct {
	Origin           domain.Origin
	InsidePrepare    bool
	PathExists       bool
	LeaseHeldByOther bool
}
