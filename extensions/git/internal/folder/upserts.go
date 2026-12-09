package folder

type Upserts interface {
	Upsert(
		space string,
		spec Spec,
		rev uint64,
	) (
		folder Folder,
		err error,
	)
}
