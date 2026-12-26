package emblem

type Icons interface {
	PutIcon(image []byte) (
		reference string,
		err error,
	)
}
