package folder

type Upserts interface {
	Upsert(
		space string,
		spec Spec,
		rev uint64,
	) (
		stored Stored,
		err error,
	)
}
