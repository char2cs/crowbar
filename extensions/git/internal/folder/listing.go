package folder

type Listing interface {
	List(space string) (
		folders []Folder,
		err error,
	)
}
