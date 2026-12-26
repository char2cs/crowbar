package feed

type Blobs interface {
	Get(
		ref string,
	) (
		[]byte,
		error,
	)
}
