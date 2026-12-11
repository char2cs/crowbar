package domain

type StorageOpKind string

const (
	StorageSet    StorageOpKind = "set"
	StorageDelete StorageOpKind = "delete"
)
