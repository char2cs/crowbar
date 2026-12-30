package note

type Writer interface {
	Put(
		space string,
		held Note,
	) error
	Delete(
		space string,
		path string,
	) error
}
