package port

type Blobs interface {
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
