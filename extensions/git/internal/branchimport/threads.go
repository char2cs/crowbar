package branchimport

type Threads interface {
	Create(
		space string,
		folder string,
	) (
		id string,
		err error,
	)
}
