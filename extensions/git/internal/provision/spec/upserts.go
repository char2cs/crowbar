package spec

type Upserts interface {
	Upsert(
		space string,
		spec Spec,
	) error
}
