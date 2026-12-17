package migrate

import (
	"fmt"
)

type Phase uint8

const (
	PreOpen Phase = iota + 1
	PostOpen
)

func (p Phase) String() string {
	switch p {
	case PreOpen:
		return "pre-open"
	case PostOpen:
		return "post-open"
	default:
		return fmt.Sprintf("phase(%d)", uint8(p))
	}
}
