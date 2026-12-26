package cleanup

type Cleaner interface {
	FolderDeleted(
		space string,
		id string,
		key string,
	) error
}
