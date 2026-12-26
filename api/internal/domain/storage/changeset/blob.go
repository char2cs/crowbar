package changeset

type Blob struct {
	Key     string
	Data    []byte
	Deleted bool
}
