package scope

type Operation string

const (
	Commit    Operation = "commit"
	MergeInto Operation = "merge-into"
	Reparent  Operation = "reparent"
	Rename    Operation = "rename"
	Remove    Operation = "remove"
)
