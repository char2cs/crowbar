package review

type Writer interface {
	Set(
		key string,
		value []byte,
		ifRevision uint64,
	) error
	Delete(
		key string,
		ifRevision uint64,
	) error
}
