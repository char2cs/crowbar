package change

type ActionKind string

const (
	Convert ActionKind = "convert"
	Delete  ActionKind = "delete"
	Record  ActionKind = "record"
)
