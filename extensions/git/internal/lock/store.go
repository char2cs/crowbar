package lock

type Store interface {
	Get(key string) (
		entry Entry,
		found bool,
		err error,
	)
	Set(
		key string,
		value []byte,
		ifRevision uint64,
	) error
}
