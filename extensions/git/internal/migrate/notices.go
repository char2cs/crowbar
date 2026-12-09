package migrate

type Notices interface {
	Set(
		thread string,
		notice Notice,
	) error
}
