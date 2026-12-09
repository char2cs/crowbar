package branchimport

type Tips interface {
	LocalTip(
		repo string,
		branch string,
	) (
		sha string,
		err error,
	)
}
