package random

import "go.bytecodealliance.org/cm"

type Imports struct {
	Bytes func(length uint64) cm.List[uint8]
}
