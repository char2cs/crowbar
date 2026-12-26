package storage

type OpKind string

const (
	Set    OpKind = "set"
	Delete OpKind = "delete"
)
