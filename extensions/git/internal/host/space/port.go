package space

type Port interface {
	Get(id string) (
		space Space,
		err error,
	)
	List() (spaces []Space)
}
