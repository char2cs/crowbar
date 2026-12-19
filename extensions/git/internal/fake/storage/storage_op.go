package storage

type StorageOp struct {
	Key        string
	Value      []byte
	IfRevision *uint64
	Removes    bool
}
