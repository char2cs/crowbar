package report

type Notices interface {
	Set(
		thread string,
		notice Notice,
	) error
}
