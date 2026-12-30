package terminal

import "cmp"

type Owner struct {
	SpaceID  string
	ThreadID string
	FolderID string
}

func (o Owner) Key() string {
	if o.ThreadID != "" {
		return o.ThreadID
	}
	return cmp.Or(o.FolderID, o.SpaceID)
}
