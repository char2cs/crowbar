package migrate

type ActionKind string

const (
	Convert ActionKind = "convert"
	Delete  ActionKind = "delete"
	Record  ActionKind = "record"
)
