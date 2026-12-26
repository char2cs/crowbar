package emblem

type ImageSource func(repo string) (
	image []byte,
	err error,
)
