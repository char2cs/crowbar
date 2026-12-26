package tree

type Threads interface {
	List(folder string) (
		threads []Thread,
		err error,
	)
	Delete(id string) error
}
