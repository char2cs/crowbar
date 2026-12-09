package snapshot

type Blobs interface {
	Get(
		ref string,
	) (
		[]byte,
		error,
	)
}
