package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
