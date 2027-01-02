package folder

import (
	"math"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	NoPosition   = -1
	LastPosition = math.MaxInt32
)

type Placement struct {
	Folder       string
	ParentThread thread.ID
	Order        int
}

func (p Placement) Parent() string {
	if p.ParentThread != "" {
		return p.ParentThread.String()
	}
	return p.Folder
}

func (p Placement) KeepingParent(
	current Placement,
) Placement {
	if p.ParentThread == "" {
		p.ParentThread = current.ParentThread
	}
	return p
}
