package storage

type Op struct {
	Key        string
	Value      []byte
	IfRevision *uint64
	Removes    bool
}
