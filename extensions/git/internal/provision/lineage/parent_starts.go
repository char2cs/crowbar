package lineage

type ParentStarts interface {
	ParentStart(
		repo string,
		parent Parent,
	) string
}
