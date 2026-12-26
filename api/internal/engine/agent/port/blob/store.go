package blob

type Store interface {
	Put(
		data []byte,
	) (
		string,
		error,
	)
	Get(
		ref string,
	) (
		[]byte,
		error,
	)
}
