package repoimport

type imageSource func(repo string) (
	image []byte,
	err error,
)
