package port

type Avatars interface {
	DataURL(login string) (
		dataURL string,
		err error,
	)
}
