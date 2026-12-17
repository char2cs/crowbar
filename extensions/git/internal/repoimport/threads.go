package repoimport

type Threads interface {
	Create(
		space string,
		folder string,
	) (
		id string,
		err error,
	)
	List(folder string) (
		ids []string,
		err error,
	)
}
