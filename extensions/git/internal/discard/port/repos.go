package port

type Repos interface {
	DefaultBranch(root string) (
		branch string,
		err error,
	)
}
