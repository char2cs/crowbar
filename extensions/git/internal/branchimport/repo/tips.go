package repo

type Tips interface {
	LocalTip(
		repo string,
		branch string,
	) (
		sha string,
		err error,
	)
}
