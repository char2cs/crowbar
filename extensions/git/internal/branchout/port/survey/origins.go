package survey

type Origins interface {
	Parent(
		space string,
		root string,
	) (
		key string,
		err error,
	)
	Start(root string) (start string)
}
