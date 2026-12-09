package tool

type ThreadWriter interface {
	Post(
		owner string,
		in Posting,
	) (
		thread Thread,
		err error,
	)
	Reply(
		owner string,
		id string,
		in Comment,
	) error
	Resolve(
		owner string,
		id string,
	) error
}
