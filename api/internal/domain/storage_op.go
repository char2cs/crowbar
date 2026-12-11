package domain

type StorageOp struct {
	Kind       StorageOpKind
	Key        string
	Value      []byte
	IfRevision *uint64
}
