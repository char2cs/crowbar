package folder

type Store interface {
	Find(
		space string,
		key string,
	) (
		folder Folder,
		found bool,
		err error,
	)
	OwnedParent(
		space string,
		key string,
	) (
		parent Folder,
		found bool,
		err error,
	)
}
