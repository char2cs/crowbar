package review

type Avatars interface {
	DataURL(login string) (
		dataURL string,
		err error,
	)
}
