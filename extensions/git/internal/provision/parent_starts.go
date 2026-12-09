package provision

type ParentStarts interface {
	ParentStart(
		repo string,
		parent Parent,
	) string
}
