package folder

import "github.com/char2cs/crowbar/api/internal/domain"

type Placement struct {
	Folder       string
	ParentThread domain.ThreadID
	Order        int
}

func (p Placement) Parent() string {
	if p.ParentThread != "" {
		return p.ParentThread.String()
	}
	return p.Folder
}
