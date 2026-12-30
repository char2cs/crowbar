package random

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/guest/handover"
)

type Imports struct {
	Release handover.Release
	Bytes   func(length uint64) cm.List[uint8]
}
