package avatar

type Source interface {
	DataURL(login string) (
		dataURL string,
		err error,
	)
	DataURLFrom(source string) (
		dataURL string,
		err error,
	)
}
