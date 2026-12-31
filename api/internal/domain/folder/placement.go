package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const NoPosition = -1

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
