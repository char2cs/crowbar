package storage

type Op struct {
	Kind       OpKind
	Key        string
	Value      []byte
	IfRevision *uint64
}
