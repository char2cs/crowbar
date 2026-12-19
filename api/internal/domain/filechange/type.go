package filechange

type Type string

const (
	Created  Type = "created"
	Modified Type = "modified"
	Deleted  Type = "deleted"
	Renamed  Type = "renamed"
)
