package terminal

type Owner struct {
	SpaceID  string
	ThreadID string
	FolderID string
}

func (o Owner) Key() string {
	if o.ThreadID != "" {
		return o.ThreadID
	}
	return o.SpaceID
}
