package record

type Store interface {
	Set(
		key string,
		value []byte,
	) error
}
