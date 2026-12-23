package changeset

type Entry struct {
	Key      string
	Value    []byte
	Revision uint64
	Deleted  bool
}
